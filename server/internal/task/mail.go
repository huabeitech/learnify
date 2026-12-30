package task

import (
	"context"
	"errors"
	"learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var delays = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}

func ExecuteMail(ctx context.Context, db *gorm.DB) error {
	return runMail(ctx, db, mail.Send)
}

func runMail(
	ctx context.Context,
	db *gorm.DB,
	send func(context.Context, *model.MailRecord) *mail.Failure,
) error {
	db = db.WithContext(ctx)
	var record *model.MailRecord
	var attempt model.MailAttempt
	err := db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		m, h := q.MailRecord, q.MailAttempt
		now := time.Now()
		r, e := m.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where(m.Status.In(string(enums.MailStatusPending), string(enums.MailStatusRetrying), string(enums.MailStatusSending)), m.NextAttemptAt.Lte(now)).
			Order(m.NextAttemptAt, m.ID).
			First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil
		}
		if e != nil {
			return e
		}
		if r.Status == enums.MailStatusSending {
			_, e = h.Where(h.MailRecordID.Eq(r.ID), h.AttemptNo.Eq(r.Attempts), h.FinishedAt.IsNull()).
				UpdateSimple(h.FinishedAt.Value(now), h.ErrorCode.Value("interrupted"), h.ErrorMessage.Value("上次发送中断，结果未知"))
			if e != nil {
				return e
			}
			if r.Attempts > len(delays) {
				_, e = m.Where(m.ID.Eq(r.ID)).
					UpdateSimple(m.Status.Value(string(enums.MailStatusFailed)), m.LastError.Value("发送中断，结果未知"), m.PayloadEncrypted.Value(""))
				return e
			}
		}
		if r.Type == enums.MailTypeActivation {
			a := q.AccountActivation
			n, e := a.Where(a.ID.Eq(r.BusinessID), a.Version.Eq(r.BusinessVersion), a.UsedAt.IsNull(), a.RevokedAt.IsNull(), a.ExpiresAt.Gt(now)).
				Count()
			if e != nil {
				return e
			}
			if n == 0 {
				_, e = m.Where(m.ID.Eq(r.ID)).
					UpdateSimple(m.Status.Value(string(enums.MailStatusCancelled)), m.PayloadEncrypted.Value(""))
				return e
			}
		}
		record = r
		r.Attempts++
		attempt = model.MailAttempt{MailRecordID: r.ID, AttemptNo: r.Attempts, StartedAt: now}
		if e = h.Create(&attempt); e != nil {
			return e
		}
		_, e = m.Where(m.ID.Eq(r.ID)).
			UpdateSimple(m.Status.Value(string(enums.MailStatusSending)), m.Attempts.Value(r.Attempts), m.NextAttemptAt.Value(now.Add(time.Minute)))
		return e
	})
	if err != nil || record == nil {
		return err
	}
	failure := send(ctx, record)
	now := time.Now()
	return db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		h, m := q.MailAttempt, q.MailRecord
		msg, code := "", ""
		if failure != nil {
			msg, code = failure.Message, failure.Code
		}
		_, e := h.Where(h.ID.Eq(attempt.ID), h.FinishedAt.IsNull()).
			UpdateSimple(h.FinishedAt.Value(now), h.Success.Value(failure == nil), h.DurationMs.Value(now.Sub(attempt.StartedAt).Milliseconds()), h.ErrorCode.Value(code), h.ErrorMessage.Value(msg))
		if e != nil {
			return e
		}
		// 旧任务不能覆盖重新签发、人工取消或其他实例已接管的状态。
		owned := m.Where(
			m.ID.Eq(record.ID),
			m.Status.Eq(string(enums.MailStatusSending)),
			m.Attempts.Eq(record.Attempts),
		)
		switch {
		case failure == nil:
			_, e = owned.UpdateSimple(
				m.Status.Value(string(enums.MailStatusSent)),
				m.SentAt.Value(now),
				m.LastError.Value(""),
				m.PayloadEncrypted.Value(""),
			)
		case failure.Permanent || record.Attempts > len(delays):
			_, e = owned.UpdateSimple(
				m.Status.Value(string(enums.MailStatusFailed)),
				m.LastError.Value(msg),
				m.PayloadEncrypted.Value(""),
			)
		default:
			_, e = owned.UpdateSimple(
				m.Status.Value(string(enums.MailStatusRetrying)),
				m.LastError.Value(msg),
				m.NextAttemptAt.Value(now.Add(delays[record.Attempts-1])),
			)
		}
		return e
	})
}
