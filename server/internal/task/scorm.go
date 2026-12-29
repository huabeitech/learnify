package task

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"learnify/server/internal/pkg/enums"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/scorm"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
)

// Claim a durable upload. An interrupted job becomes eligible again after the lease.
func ProcessScorm(ctx context.Context, db *gorm.DB) error {
	var row *model.CourseScormPackage
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx).CourseScormPackage
		var e error
		row, e = q.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where(q.Status.Eq(string(enums.ScormPackageStatusPending))).
			Or(q.Where(q.Status.Eq(string(enums.ScormPackageStatusProcessing)), q.UpdatedAt.Lt(time.Now().Add(-time.Hour)))).
			Order(q.ID).
			First()
		if e != nil {
			return e
		}
		_, e = q.Where(q.ID.Eq(row.ID)).
			UpdateSimple(q.Status.Value(string(enums.ScormPackageStatusProcessing)))
		return e
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	q := repositories.Use(tenant.DB(db, tenant.WithOrganization(ctx, row.OrganizationID)))
	p, a := q.CourseScormPackage, q.Attachment
	file, err := a.Where(a.ID.Eq(row.AttachmentID)).First()
	if err != nil {
		return err
	}
	work, cancel := context.WithTimeout(ctx, 50*time.Minute)
	defer cancel()
	manifest, issue, err := extractScorm(work, file, q, row.ID)
	update := p.Where(p.ID.Eq(row.ID), p.Status.Eq(string(enums.ScormPackageStatusProcessing)))
	if err != nil {
		if issue == "" {
			issue = "课件处理失败，请重试或更换文件"
		}
		_, e := update.UpdateSimple(
			p.Status.Value(string(enums.ScormPackageStatusFailed)),
			p.Error.Value(issue),
		)
		return errors.Join(e, err)
	}
	title := manifest.Title
	if title == "" {
		title = strings.TrimSuffix(file.Name, ".zip")
	}
	_, err = update.UpdateSimple(
		p.Title.Value(title),
		p.Version.Value(manifest.Version),
		p.Status.Value(string(enums.ScormPackageStatusReady)),
	)
	return err
}

func extractScorm(
	ctx context.Context,
	file *model.Attachment,
	q *repositories.Query,
	id uint64,
) (scorm.Manifest, string, error) {
	var m scorm.Manifest
	src := storage.Location{Provider: file.StorageType, ObjectKey: file.ObjectKey}
	stream, e := src.Open(ctx)
	if e != nil {
		return m, "", e
	}
	defer stream.Close()
	tmp, e := os.CreateTemp("", "learnify-scorm-*.zip")
	if e != nil {
		return m, "", e
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, e = io.CopyN(tmp, stream, file.Size); e != nil {
		return m, "", e
	}
	z, e := zip.NewReader(tmp, file.Size)
	if e != nil {
		return m, "请选择有效的 ZIP 课件", e
	}
	cfg := config.Scorm()
	m, e = scorm.Parse(z, cfg.MaxFiles, cfg.MaxExtractMB<<20, cfg.MaxUploadMB<<20)
	if e != nil {
		return m, e.Error(), e
	}
	// Persist the inventory before writing so cleanup can recover partial extractions.
	raw, e := json.Marshal(m)
	if e != nil {
		return m, "", e
	}
	p := q.CourseScormPackage
	if _, e = p.Where(p.ID.Eq(id)).UpdateSimple(p.Manifest.Value(string(raw))); e != nil {
		return m, "", e
	}
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		dst := storage.Location{
			Provider:  file.StorageType,
			ObjectKey: file.ObjectKey + ".files/" + f.Name,
		}
		if e = writeResource(ctx, dst, f); e != nil {
			return m, "", e
		}
	}
	return m, "", nil
}

func writeResource(ctx context.Context, dst storage.Location, f *zip.File) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	if err = dst.Delete(ctx); err != nil {
		return err
	}
	if f.UncompressedSize64 == 0 {
		store, e := storage.For(dst.Provider)
		if e != nil {
			return e
		}
		return store.Write(ctx, dst.ObjectKey, nil)
	}
	if err = dst.WriteStream(ctx, r, int64(f.UncompressedSize64)); err != nil {
		return err
	}
	// Read through EOF to verify the ZIP checksum even on exact-length writes.
	if n, e := r.Read(make([]byte, 1)); n != 0 || e != io.EOF {
		return zip.ErrChecksum
	}
	return nil
}
