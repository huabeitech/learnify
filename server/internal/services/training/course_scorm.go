package training

import (
	"context"
	"encoding/json"
	"io"
	"learnify/server/internal/services/entitlement"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gen"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/scorm"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
)

func (*trainingService) UploadScorm(s *Scope, h *multipart.FileHeader) (dto.ScormPackage, error) {
	var out dto.ScormPackage
	if e := entitlement.Check(s.DB, tenant.ID(s.DB), "scorm"); e != nil {
		return out, e
	}
	if !strings.EqualFold(filepath.Ext(h.Filename), ".zip") || h.Size <= 0 ||
		h.Size > config.Scorm().MaxUploadMB<<20 {
		return out, invalid("请选择大小符合限制的 ZIP 课件")
	}
	r, err := h.Open()
	if err != nil {
		return out, err
	}
	defer r.Close()
	return s.storeScorm(h.Filename, r, h.Size, nil, 0)
}

func (s *Scope) storeScorm(
	name string,
	r io.Reader,
	size int64,
	source *uint64,
	revision int,
) (dto.ScormPackage, error) {
	var out dto.ScormPackage
	if size > config.Scorm().MaxUploadMB<<20 {
		return out, invalid("课件超过上传大小限制")
	}
	loc, err := storage.Reserve(
		storage.UploadOptions{
			OrganizationID: tenant.ID(s.DB),
			Purpose:        storage.CourseScorm,
			Extension:      "zip",
		},
	)
	if err != nil {
		return out, err
	}
	if err = loc.WriteStream(s.DB.Statement.Context, r, size); err != nil {
		return out, err
	}
	file := &model.Attachment{
		Name:        name,
		Size:        size,
		ContentType: "application/zip",
		StorageType: loc.Provider,
		ObjectKey:   loc.ObjectKey,
		CreatedBy:   s.User,
		UpdatedBy:   s.User,
	}
	err = s.Tx(func(tx *Scope) error {
		if e := tx.Q.Attachment.Create(file); e != nil {
			return e
		}
		row := &model.CourseScormPackage{
			AttachmentID: file.ID, CoursewareID: source, CoursewareRevision: revision,
			Title:    strings.TrimSuffix(file.Name, filepath.Ext(file.Name)),
			Status:   "pending",
			Manifest: "{}",
		}
		if e := tx.Q.CourseScormPackage.Create(row); e != nil {
			return e
		}
		var e error
		out, e = renders.ScormPackage(row, file)
		return e
	})
	if err != nil {
		_ = loc.Delete(context.Background())
	}
	return out, err
}

func (*trainingService) ScormFile(
	s *Scope,
	id uint64,
) (*model.CourseScormPackage, *model.Attachment, error) {
	p, a := s.Q.CourseScormPackage, s.Q.Attachment
	row, e := p.Where(p.ID.Eq(id)).First()
	if e != nil {
		return nil, nil, e
	}
	f, e := a.Where(a.ID.Eq(row.AttachmentID)).First()
	return row, f, e
}
func (*trainingService) ScormInfo(s *Scope, id uint64, retry bool) (dto.ScormPackage, error) {
	if retry {
		if e := entitlement.Check(s.DB, tenant.ID(s.DB), "scorm"); e != nil {
			return dto.ScormPackage{}, e
		}
		p := s.Q.CourseScormPackage
		if _, e := p.Where(p.ID.Eq(id), p.Status.Eq("failed")).UpdateSimple(p.Status.Value("pending"), p.Error.Value("")); e != nil {
			return dto.ScormPackage{}, e
		}
	}
	row, file, err := TrainingService.ScormFile(s, id)
	if err != nil {
		return dto.ScormPackage{}, err
	}
	return renders.ScormPackage(row, file)
}

func CleanupScorm(ctx context.Context, db *gorm.DB) error {
	q := repositories.Use(db.WithContext(ctx))
	p, l := q.CourseScormPackage, q.CourseChapter
	rows, err := p.Where(p.Status.In("ready", "failed"), p.UpdatedAt.Lt(time.Now().Add(-24*time.Hour))).
		Not(gen.Exists(l.Where(l.ScormPackageID.EqCol(p.ID)))).
		Limit(20).
		Find()
	if err != nil {
		return err
	}
	for _, row := range rows {
		s := NewScope(tenant.DB(db, tenant.WithOrganization(ctx, row.OrganizationID)), "")
		err = s.Tx(func(tx *Scope) error {
			p, l, a := tx.Q.CourseScormPackage, tx.Q.CourseChapter, tx.Q.Attachment
			r, e := p.Clauses(lock).Where(p.ID.Eq(row.ID), p.Status.In("ready", "failed")).First()
			if missing(e) {
				return nil
			}
			if e != nil {
				return e
			}
			if n, e := l.Where(l.ScormPackageID.Eq(r.ID)).Count(); e != nil || n != 0 {
				return e
			}
			f, e := a.Where(a.ID.Eq(r.AttachmentID)).First()
			if e != nil {
				return e
			}
			var m scorm.Manifest
			if e = json.Unmarshal([]byte(r.Manifest), &m); e != nil {
				return e
			}
			loc := storage.Location{Provider: f.StorageType, ObjectKey: f.ObjectKey}
			for _, name := range m.Files {
				loc.ObjectKey = f.ObjectKey + ".files/" + name
				if e = loc.Delete(ctx); e != nil {
					return e
				}
			}
			loc.ObjectKey = f.ObjectKey
			if e = loc.Delete(ctx); e != nil {
				return e
			}
			if _, e = a.Where(a.ID.Eq(f.ID)).Delete(); e != nil {
				return e
			}
			_, e = p.Where(p.ID.Eq(r.ID)).Delete()
			return e
		})
		if err != nil {
			return err
		}
	}
	return nil
}
