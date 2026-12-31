package services

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gorm"
)

func (*examService) checkExamRecusal(s *Scope, exam *model.Exam) error {
	if exam.Integrity == nil || examPhase(exam, time.Now()) == dto.ExamClosed {
		return nil
	}
	p := s.Q.ExamParticipant
	count, err := p.Where(p.ExamID.Eq(exam.ID), p.UserID.Eq(s.User)).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return httpx.NewError(httpx.CodeForbidden, "你在本场应考名单中，考试结束前不能查看或评阅答卷")
	}
	return nil
}

func (*examService) integrityAttempt(
	s *Scope,
	id, attemptID string,
	write bool,
) (*dto.ExamIntegrity, *model.ExamAttempt, error) {
	e, a := s.Q.Exam, s.Q.ExamAttempt
	exam, err := e.Where(e.ID.Eq(id), e.PublishedAt.IsNotNull(), e.Integrity.IsNotNull()).First()
	if err != nil {
		return nil, nil, err
	}
	if err = ExamService.checkExamRecusal(s, exam); err != nil {
		return nil, nil, err
	}
	query := a.Where(
		a.ID.Eq(attemptID),
		a.ExamID.Eq(id),
		a.Status.Eq(string(enums.ExamAttemptStatusSubmitted)),
	)
	if write {
		query = query.Clauses(lock)
	}
	row, err := query.First()
	if err != nil {
		return nil, nil, err
	}
	p, err := examIntegrity(exam)
	return p, row, err
}

func (*examService) Integrity(
	s *Scope,
	id, attemptID string,
) (dto.ExamIntegrityDetail, error) {
	p, row, err := ExamService.integrityAttempt(s, id, attemptID, false)
	if err != nil {
		return dto.ExamIntegrityDetail{}, err
	}
	out := dto.ExamIntegrityDetail{
		Policy:        *p,
		TraceCode:     text(row.TraceCode),
		Count:         row.LeaveCount,
		TotalMillis:   row.LeaveMillis,
		LongestMillis: row.LongestMillis,
		Status:        row.IntegrityStatus,
		Revision:      row.IntegrityRevision,
		Own:           row.UserID == s.User,
		Cleared:       row.EventsCleared,
		Events:        []dto.ExamEvent{},
	}
	v := s.Q.ExamEvent
	err = v.Where(v.AttemptID.Eq(attemptID)).
		Select(v.Kind, v.At, v.DurationMillis, v.Position, v.Decision, v.Note, v.ActorName).
		Order(v.At, v.ID).
		Scan(&out.Events)
	return out, err
}

func (*examService) DecideIntegrity(
	s *Scope,
	id, attemptID string,
	in dto.IntegrityDecision,
) error {
	in.Note = strings.TrimSpace(in.Note)
	if in.Note == "" || utf8.RuneCountInString(in.Note) > 500 ||
		(in.Decision != "follow_up" && in.Decision != "completed") {
		return invalid("请选择处理方式，填写 1–500 字复核意见")
	}
	return s.Tx(func(tx *Scope) error {
		_, row, err := ExamService.integrityAttempt(tx, id, attemptID, true)
		if err != nil {
			return err
		}
		if row.UserID == tx.User {
			return httpx.NewError(httpx.CodeForbidden, "不能复核自己的考试记录")
		}
		if row.IntegrityRevision != in.Revision ||
			(row.IntegrityStatus != "pending" && row.IntegrityStatus != "follow_up") {
			return conflict("复核状态已更新，请刷新后重试")
		}
		u := tx.Q.User
		user, err := u.Where(u.ID.Eq(tx.User)).First()
		if err != nil {
			return err
		}
		name := user.DisplayName
		if name == "" {
			name = user.UsernameText()
		}
		err = tx.Q.ExamEvent.Create(
			&model.ExamEvent{
				AttemptID: row.ID,
				Kind:      "review",
				At:        time.Now(),
				ActorID:   &tx.User,
				ActorName: name,
				Note:      in.Note,
				Decision:  in.Decision,
			},
		)
		if err != nil {
			return err
		}
		a := tx.Q.ExamAttempt
		_, err = a.Where(a.ID.Eq(row.ID)).
			UpdateSimple(a.IntegrityRevision.Value(row.IntegrityRevision+1), a.IntegrityStatus.Value(in.Decision))
		if err == nil && in.Decision == "completed" {
			e := tx.Q.Exam
			exam, err := e.Where(e.ID.Eq(id)).First()
			if err != nil {
				return err
			}
			return CertificateService.gradedAward(tx, exam, row)
		}
		return err
	})
}

// Clear raw window events in small batches. Review decisions and totals remain.
func ClearExamEvents(ctx context.Context, db *gorm.DB) error {
	q := repositories.Use(db.WithContext(ctx))
	a, e := q.ExamAttempt, q.Exam
	rows, err := a.Join(e, e.ID.EqCol(a.ExamID), e.OrganizationID.EqCol(a.OrganizationID)).
		Where(e.EndAt.Lt(time.Now().AddDate(0, 0, -90)), a.Status.Eq("submitted"), a.TraceCode.IsNotNull(), a.EventsCleared.Is(false), a.IntegrityStatus.In("", "completed")).
		Select(a.ID, a.OrganizationID).
		Order(a.ID).
		Limit(500).
		Find()
	if err != nil {
		return err
	}
	for _, r := range rows {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, r.OrganizationID))
		err = NewScope(scoped, "").Tx(func(tx *Scope) error {
			a, v := tx.Q.ExamAttempt, tx.Q.ExamEvent
			res, err := a.Where(a.ID.Eq(r.ID), a.EventsCleared.Is(false), a.IntegrityStatus.In("", "completed")).
				UpdateSimple(a.EventsCleared.Value(true), a.WindowKey.Value(""))
			if err != nil || res.RowsAffected == 0 {
				return err
			}
			_, err = v.Where(v.AttemptID.Eq(r.ID), v.Kind.Neq("review")).Delete()
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}
