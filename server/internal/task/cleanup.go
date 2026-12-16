package task

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
)

// Expired tasks retain their summary. Deleting an already removed object is safe on retry.
func Cleanup(ctx context.Context, db *gorm.DB) error {
	q := repositories.Use(db.WithContext(ctx)).ImportTask
	expired, e := q.Where(q.ExpiresAt.Lte(time.Now()), q.SourceAttachmentID.Gt(0)).Limit(100).Find()
	if e != nil {
		return e
	}
	for _, t := range expired {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, t.OrganizationID))
		e = scoped.Transaction(func(tx *gorm.DB) error {
			queries := repositories.Use(tx)
			tasks, files, items := queries.ImportTask, queries.Attachment, queries.ImportTaskItem
			row, e := tasks.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where(tasks.ID.Eq(t.ID)).
				First()
			if e != nil || row.SourceAttachmentID == 0 {
				return e
			}
			file, e := files.Where(files.ID.Eq(row.SourceAttachmentID)).First()
			if e != nil {
				return e
			}
			location := storage.Location{Provider: file.StorageType, ObjectKey: file.ObjectKey}
			if e = location.Delete(ctx); e != nil {
				return e
			}
			if _, e = files.Where(files.ID.Eq(file.ID)).Delete(); e != nil {
				return e
			}
			if _, e = items.Where(items.TaskID.Eq(t.ID)).Delete(); e != nil {
				return e
			}
			_, e = tasks.Where(tasks.ID.Eq(t.ID)).UpdateSimple(tasks.SourceAttachmentID.Value(0))
			return e
		})
		if e != nil {
			return e
		}
	}
	return nil
}
