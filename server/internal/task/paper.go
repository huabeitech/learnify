package task

import (
	"context"
	"errors"
	"learnify/server/internal/pkg/enums"
	"time"

	"learnify/server/internal/logging"
	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"

	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CleanupPapers only owns the originals and editable content. A deleted
// workspace is terminal, so its inputs can no longer be used by a worker.
func CleanupPapers(ctx context.Context, db *gorm.DB) error {
	ctx = logging.PrivateSQL(ctx)
	queries := repositories.Use(db.WithContext(ctx))
	q, w := queries.PaperImport, queries.AIWorkspace
	rows, err := q.Where(
		q.ExpiresAt.Lte(time.Now()),
		q.CleanedAt.IsNull(),
		gen.Exists(
			w.Where(w.TaskID.EqCol(q.AITaskID), w.Status.Eq(string(model.WorkspaceDeleted))),
		),
	).
		Select(q.ID, q.OrganizationID).Order(q.ExpiresAt, q.ID).Limit(100).Find()
	if err != nil {
		return err
	}
	var failures []error
	for _, r := range rows {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, r.OrganizationID))
		err = scoped.Transaction(func(tx *gorm.DB) error {
			queries := repositories.Use(tx)
			q := queries.PaperImport
			row, e := q.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where(q.ID.Eq(r.ID), q.ExpiresAt.Lte(time.Now()), q.CleanedAt.IsNull()).First()
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return nil
			}
			if e != nil {
				return e
			}
			return clearPaperDraft(ctx, queries, row)
		})
		if err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func clearPaperDraft(
	ctx context.Context,
	queries *repositories.Query,
	row *model.PaperImport,
) error {
	sources := queries.PaperImportSource
	files, err := sources.Where(sources.ImportID.Eq(row.ID)).Find()
	if err != nil {
		return err
	}
	a := queries.Attachment
	for _, src := range files {
		file, err := a.Where(a.ID.Eq(src.FileID)).First()
		if err != nil {
			return err
		}
		loc := storage.Location{Provider: file.StorageType, ObjectKey: file.ObjectKey}
		if err = loc.Delete(ctx); err != nil {
			return err
		}
		if _, err = a.Where(a.ID.Eq(file.ID)).Delete(); err != nil {
			return err
		}
	}
	if _, err = sources.Where(sources.ImportID.Eq(row.ID)).
		UpdateSimple(sources.FileID.Value(0), sources.ContentHash.Value("")); err != nil {
		return err
	}
	items := queries.PaperImportItem
	if _, err = items.Where(items.ImportID.Eq(row.ID)).Delete(); err != nil {
		return err
	}
	if row.Status != enums.PaperImportStatusPublished {
		row.Status = enums.PaperImportStatusExpired
	}
	q := queries.PaperImport
	_, err = q.Where(q.ID.Eq(row.ID)).UpdateSimple(q.Status.Value(string(row.Status)),
		q.CleanedAt.Value(time.Now()), q.ErrorMessage.Value(""),
		q.ProgressEvents.Value("[]"), q.Sources.Value("[]"), q.Draft.Value("{}"))
	return err
}
