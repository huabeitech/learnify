package training

import (
	"context"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"

	"github.com/google/uuid"
	"gorm.io/gen"
	"gorm.io/gorm"
)

// CleanupCourseDocuments gives unsaved uploads a day to be linked to a chapter.
// Both draft and published chapters own references. Recheck under the same
// source lock used by draft saves, retries and the agent's completion callback.
func CleanupCourseDocuments(ctx context.Context, db *gorm.DB) error {
	prefix, err := storage.CourseMaterial.Prefix(0)
	if err != nil {
		return err
	}
	q := repositories.Use(db.WithContext(ctx))
	a, l := q.Attachment, q.CourseChapter
	files, e := a.Where(a.ObjectKey.Like(prefix+"%"), a.CreatedAt.Lt(time.Now().Add(-24*time.Hour))).
		Not(gen.Exists(l.Where(l.AttachmentID.EqCol(a.ID)))).
		Order(a.ID).
		Limit(100).
		Find()
	if e != nil {
		return e
	}
	for _, file := range files {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, file.OrganizationID))
		s := NewScope(scoped, file.CreatedBy)
		var staged []*model.AIWorkspaceFile
		e = s.Tx(func(tx *Scope) error {
			source, e := tx.courseSource(file.ID, true)
			if missing(e) {
				return nil
			}
			if e != nil {
				return e
			}
			chapters := tx.Q.CourseChapter
			n, e := chapters.Where(chapters.AttachmentID.Eq(file.ID)).Count()
			if e != nil || n != 0 {
				return e
			}
			state, preview, e := tx.documentState(source)
			if e != nil || state.Status == "processing" {
				return e
			}
			ids := []uint64{file.ID}
			if preview != 0 && preview != file.ID {
				ids = append(ids, preview)
			}
			attachments := tx.Q.Attachment
			objects, e := attachments.Where(attachments.ID.In(ids...)).Find()
			if e != nil {
				return e
			}
			// Transfer ownership back to the durable staged-file sweeper. Failed
			// storage deletes and process interruptions will be retried after commit.
			for _, object := range objects {
				stage := &model.AIWorkspaceFile{
					Path:      uuid.NewString(),
					Operation: uuid.NewString(),
					Purpose:   model.FileInput,
					Ownership: model.FileOwned,
					Status:    model.FilePending,
					Provider:  object.StorageType,
					ObjectKey: object.ObjectKey,
					Size:      object.Size,
					Origin:    "{}",
				}
				if e = tx.Q.AIWorkspaceFile.Create(stage); e != nil {
					return e
				}
				staged = append(staged, stage)
			}
			p := tx.Q.CourseReadingPosition
			if _, e = p.Where(p.AttachmentID.Eq(file.ID)).Delete(); e != nil {
				return e
			}
			_, e = attachments.Where(attachments.ID.In(ids...)).Delete()
			return e
		})
		if e != nil {
			return e
		}
		aitask.DiscardInputs(scoped, staged)
	}
	return nil
}
