package renders

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
)

// Resolve only IDs encountered while rendering already permission-filtered
// fields. No public object route, storage key or reusable signed link is exposed.
type imageSet map[string]string

func (images imageSet) resolve(ctx context.Context, ref string) (string, error) {
	if v, ok := images[ref]; ok {
		return v, nil
	}
	if _, e := uuid.Parse(ref); e != nil || tenant.OrganizationID(ctx) == 0 {
		return "", nil
	}
	q := repositories.Use(tenant.DB(sqls.DB(), ctx))
	a := q.QuestionAsset
	asset, e := a.Where(a.ID.Eq(ref)).First()
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	return images.load(ctx, q, ref, asset.AttachmentID)
}

func (images imageSet) load(
	ctx context.Context,
	q *repositories.Query,
	ref string,
	id uint64,
) (string, error) {
	a := q.Attachment
	row, e := a.Where(a.ID.Eq(id), a.ContentType.Eq("image/png")).First()
	if e != nil {
		return "", e
	}
	src, e := (storage.Location{Provider: row.StorageType, ObjectKey: row.ObjectKey}).Open(ctx)
	if e != nil {
		return "", e
	}
	defer src.Close()
	data, e := io.ReadAll(io.LimitReader(src, (10<<20)+1))
	if e != nil {
		return "", e
	}
	if int64(len(data)) != row.Size || http.DetectContentType(data) != "image/png" {
		return "", errors.New("无效的试卷素材")
	}
	images[ref] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	return images[ref], nil
}

// ImportImages may only resolve draft assets within this user's live import.
func ImportImages(db *gorm.DB, owner string, id uint64, refs []string) (map[string]string, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	q := repositories.Use(db)
	a := q.PaperImport
	row, e := a.Where(a.ID.Eq(id), a.CreatedBy.Eq(owner), a.ExpiresAt.Gt(time.Now())).First()
	if e != nil {
		return nil, e
	}
	if row.Status == enums.PaperImportStatusPublished {
		return PublishedImages(db.Statement.Context, refs)
	}
	if row.Status != enums.PaperImportStatusReview {
		return nil, nil
	}
	w := q.AIWorkspace
	space, e := w.Where(w.TaskID.Eq(row.AITaskID), w.Status.Eq(string(model.WorkspaceRetained)), w.ExpiresAt.Gt(time.Now())).
		First()
	if e != nil {
		return nil, e
	}
	f := q.AIWorkspaceFile
	files, e := f.Where(
		f.WorkspaceID.Eq(space.ID),
		f.Status.Eq(string(model.FileReady)),
		f.Purpose.Eq(string(model.FileAsset)),
		f.Operation.In(refs...),
	).
		Find()
	if e != nil {
		return nil, e
	}
	images := imageSet{}
	for _, file := range files {
		if _, e = images.load(db.Statement.Context, q, file.Operation, file.AttachmentID); e != nil {
			return nil, e
		}
	}
	return images, nil
}

func PublishedImages(ctx context.Context, refs []string) (map[string]string, error) {
	images := imageSet{}
	for _, ref := range refs {
		if _, e := images.resolve(ctx, ref); e != nil {
			return nil, e
		}
	}
	return images, nil
}
