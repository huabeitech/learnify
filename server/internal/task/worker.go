package task

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
)

// NextRunAt acts as the lease deadline while running. AttemptCount fences stale workers.
func Execute(ctx context.Context, db *gorm.DB) error {
	var t *model.ImportTask
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx).ImportTask
		var e error
		t, e = q.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where(q.Status.In("queued", "running"), q.NextRunAt.Lte(time.Now())).
			Order(q.NextRunAt, q.ID).
			First()
		if e != nil {
			return e
		}
		t.AttemptCount++
		_, e = q.Where(q.ID.Eq(t.ID)).
			UpdateSimple(q.AttemptCount.Value(t.AttemptCount), q.Status.Value("running"), q.NextRunAt.Value(time.Now().Add(time.Minute)))
		return e
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	scoped := tenant.DB(db, tenant.WithOrganization(ctx, t.OrganizationID))
	q := repositories.Use(scoped).ImportTask
	owned := q.Where(q.ID.Eq(t.ID), q.AttemptCount.Eq(t.AttemptCount), q.Status.Eq("running"))
	h, ok := handlers[t.Kind]
	if !ok || h.Version != t.SchemaVersion {
		err = invalid("无法识别导入模板版本")
	} else {
		err = process(scoped, t, h)
	}
	status, msg := "completed", ""
	if err != nil {
		var business *httpx.CodeError
		if errors.As(err, &business) {
			msg = business.Message
		} else if t.AttemptCount < 3 {
			return err
		} else {
			msg = "后台处理失败，请联系管理员"
		}
		status = "failed"
	}
	_, e := owned.UpdateSimple(
		q.Status.Value(status),
		q.ErrorMessage.Value(msg),
		q.FinishedAt.Value(time.Now()),
		q.ExpiresAt.Value(time.Now().AddDate(0, 0, 30)),
	)
	return e
}
func process(db *gorm.DB, t *model.ImportTask, h Handler) error {
	if e := services.CheckImportPermission(db, t.CreatedBy, h.Permission); e != nil {
		return e
	}
	sheet, e := source(db, t, h)
	if e != nil {
		return e
	}
	q := repositories.Use(db).ImportTask
	if _, e = q.Where(q.ID.Eq(t.ID), q.AttemptCount.Eq(t.AttemptCount)).UpdateSimple(q.TotalCount.Value(len(sheet.Rows))); e != nil {
		return e
	}
	return processRows(db, t, h, sheet.Rows)
}
