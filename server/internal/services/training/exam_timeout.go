package training

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
)

func SettleExpiredExams(ctx context.Context, db *gorm.DB) error {
	a := repositories.Use(db.WithContext(ctx)).ExamAttempt
	now := time.Now()
	rows, err := a.Where(a.Status.Eq(string(enums.ExamAttemptStatusInProgress)), a.DeadlineAt.Lte(now)).
		Select(a.ID, a.OrganizationID).
		Order(a.DeadlineAt, a.ID).
		Limit(100).
		Find()
	if err != nil {
		return err
	}
	var result error
	for _, row := range rows {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, row.OrganizationID))
		err := NewScope(scoped, "").Tx(func(tx *Scope) error {
			a, e := tx.Q.ExamAttempt, tx.Q.Exam
			attempt, err := a.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where(a.ID.Eq(row.ID), a.Status.Eq(string(enums.ExamAttemptStatusInProgress))).
				First()
			if missing(err) {
				return nil
			}
			if err != nil {
				return err
			}
			exam, err := e.Where(e.ID.Eq(attempt.ExamID)).First()
			if err != nil {
				return err
			}
			return tx.settleExpiredExam(exam, attempt, now)
		})
		result = errors.Join(result, err)
	}
	return result
}
