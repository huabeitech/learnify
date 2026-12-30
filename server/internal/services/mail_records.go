package services

import (
	"context"
	"encoding/json"
	"learnify/server/internal/pkg/enums"
	"strings"
	"time"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
)

func mailSummary(r *model.MailRecord, a *model.AccountActivation) dto.MailSummary {
	recipient := r.Recipient
	if local, domain, ok := strings.Cut(recipient, "@"); ok && local != "" {
		recipient = string([]rune(local)[0]) + "***@" + domain
	}
	return dto.MailSummary{
		ID:               r.ID,
		OrganizationID:   r.OrganizationID,
		OrganizationName: r.OrganizationName,
		Recipient:        recipient,
		Subject:          r.Subject,
		Type:             r.Type,
		Status:           r.Status,
		Attempts:         r.Attempts,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
		SentAt:           r.SentAt,
		CanResend: r.Type == enums.MailTypeActivation && a != nil &&
			a.Version == r.BusinessVersion &&
			a.UsedAt == nil &&
			a.RevokedAt == nil &&
			(r.Status == enums.MailStatusFailed || r.Status == enums.MailStatusSent),
	}
}

func MailRecords(ctx context.Context, in dto.MailQuery) (dto.PageResult[dto.MailSummary], error) {
	var result dto.PageResult[dto.MailSummary]
	q := repositories.Use(sqls.DB().WithContext(ctx))
	m := q.MailRecord
	query := m.WithContext(ctx)
	if in.Type != "" && !in.Type.Valid() ||
		in.Status != "" && !in.Status.Valid() {
		return result, entitlement.Invalid("邮件筛选条件错误")
	}
	if in.Status != "" {
		query = query.Where(m.Status.Eq(string(in.Status)))
	}
	if in.Type != "" {
		query = query.Where(m.Type.Eq(string(in.Type)))
	}
	if in.Keyword != "" {
		k := "%" + strings.TrimSpace(in.Keyword) + "%"
		query = query.Where(
			m.Where(m.Subject.Like(k)).Or(m.Recipient.Like(k)).Or(m.OrganizationName.Like(k)),
		)
	}
	if in.Start != "" && in.End != "" && in.Start > in.End {
		return result, entitlement.Invalid("起始日期不能晚于结束日期")
	}
	for i, v := range []string{in.Start, in.End} {
		if v == "" {
			continue
		}
		date, e := time.ParseInLocation(time.DateOnly, v, time.FixedZone("CST", 8*3600))
		if e != nil {
			return result, entitlement.Invalid("日期格式错误")
		}
		if i == 0 {
			query = query.Where(m.CreatedAt.Gte(date))
		} else {
			query = query.Where(m.CreatedAt.Lt(date.AddDate(0, 0, 1)))
		}
	}
	rows, total, e := query.Order(m.ID.Desc()).FindByPage(in.Offset(), in.PageSize)
	if e != nil || len(rows) == 0 {
		return dto.NewPageResult([]dto.MailSummary{}, total), e
	}
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		if r.Type == enums.MailTypeActivation {
			ids = append(ids, r.BusinessID)
		}
	}
	a := q.AccountActivation
	byID := map[uint64]*model.AccountActivation{}
	if len(ids) > 0 {
		records, err := a.Where(a.ID.In(ids...)).Find()
		if err != nil {
			return result, err
		}
		for _, v := range records {
			byID[v.ID] = v
		}
	}
	for _, r := range rows {
		result.Items = append(result.Items, mailSummary(r, byID[r.BusinessID]))
	}
	result.Total = total
	return result, nil
}

func MailRecord(ctx context.Context, id uint64) (dto.MailDetail, error) {
	var d dto.MailDetail
	q := repositories.Use(sqls.DB().WithContext(ctx))
	m, a, h := q.MailRecord, q.AccountActivation, q.MailAttempt
	r, e := m.Where(m.ID.Eq(id)).First()
	if e != nil {
		return d, e
	}
	var activation *model.AccountActivation
	if r.Type == enums.MailTypeActivation {
		activation, e = a.Where(a.ID.Eq(r.BusinessID)).First()
		if e != nil {
			return d, e
		}
		d.Pending = activation.UsedAt == nil && activation.RevokedAt == nil
	}
	d.MailSummary = mailSummary(r, activation)
	d.Recipient = r.Recipient
	d.Sender = r.SenderName + " <" + r.Sender + ">"
	d.Operator = r.OperatorName
	d.NextAttemptAt = r.NextAttemptAt
	d.LastError = r.LastError
	var content mail.Content
	if e = json.Unmarshal([]byte(r.Content), &content); e != nil {
		return d, e
	}
	d.Preview, _, e = mail.Render(content, "")
	if e != nil {
		return d, e
	}
	attempts, e := h.Where(h.MailRecordID.Eq(id)).Order(h.AttemptNo.Desc()).Find()
	d.History = []dto.MailAttempt{}
	for _, v := range attempts {
		d.History = append(
			d.History,
			dto.MailAttempt{
				Number: v.AttemptNo, Success: v.Success, Error: v.ErrorMessage,
				StartedAt: v.StartedAt, FinishedAt: v.FinishedAt, Duration: v.DurationMs,
			},
		)
	}
	return d, e
}
