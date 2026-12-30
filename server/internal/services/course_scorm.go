package services

import (
	"context"
	"encoding/json"
	"io"
	"learnify/server/internal/pkg/enums"
	"mime/multipart"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/scorm"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"

	"gorm.io/gen"
	"gorm.io/gorm"
)

func (*courseService) UploadScorm(s *Scope, h *multipart.FileHeader) (dto.ScormPackage, error) {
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
	return CourseService.storeScorm(s, h.Filename, r, h.Size, nil, 0)
}

func (*courseService) storeScorm(
	s *Scope,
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
		if err := entitlement.CheckStorage(tx.DB, tenant.ID(tx.DB), file.Size); err != nil {
			return err
		}
		if e := tx.Q.Attachment.Create(file); e != nil {
			return e
		}
		row := &model.CourseScormPackage{
			AttachmentID: file.ID, CoursewareID: source, CoursewareRevision: revision,
			Title:    strings.TrimSuffix(file.Name, filepath.Ext(file.Name)),
			Status:   enums.ScormPackageStatusPending,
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

func (*courseService) ScormFile(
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
func (*courseService) ScormInfo(s *Scope, id uint64, retry bool) (dto.ScormPackage, error) {
	if retry {
		if e := entitlement.Check(s.DB, tenant.ID(s.DB), "scorm"); e != nil {
			return dto.ScormPackage{}, e
		}
		p := s.Q.CourseScormPackage
		if _, e := p.Where(p.ID.Eq(id), p.Status.Eq(string(enums.ScormPackageStatusFailed))).UpdateSimple(p.Status.Value(string(enums.ScormPackageStatusPending)), p.Error.Value("")); e != nil {
			return dto.ScormPackage{}, e
		}
	}
	row, file, err := CourseService.ScormFile(s, id)
	if err != nil {
		return dto.ScormPackage{}, err
	}
	return renders.ScormPackage(row, file)
}

func CleanupScorm(ctx context.Context, db *gorm.DB) error {
	q := repositories.Use(db.WithContext(ctx))
	p, l := q.CourseScormPackage, q.CourseChapter
	rows, err := p.Where(p.Status.In(string(enums.ScormPackageStatusReady), string(enums.ScormPackageStatusFailed)), p.UpdatedAt.Lt(time.Now().Add(-24*time.Hour))).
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
			r, e := p.Clauses(lock).
				Where(p.ID.Eq(row.ID), p.Status.In(string(enums.ScormPackageStatusReady), string(enums.ScormPackageStatusFailed))).
				First()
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

func (*courseService) scormLesson(
	s *Scope,
	id, ch uint64,
) (*model.Course, *model.CourseEnrollment, *model.CourseChapter, error) {
	course, _, err := LearningService.learningCourse(s, "learning", id)
	if err != nil {
		return nil, nil, nil, err
	}
	e, l := s.Q.CourseEnrollment, s.Q.CourseChapter
	row, err := e.Clauses(lock).Where(e.ID.Eq(id), e.UserID.Eq(s.User)).First()
	if err != nil {
		return nil, nil, nil, err
	}
	lesson, err := l.Where(l.ID.Eq(ch), l.CourseID.Eq(course.ID), l.IsDraft.Is(false), l.Kind.Eq(string(enums.LessonKindScorm)), l.ScormPackageID.IsNotNull()).
		First()
	if err != nil {
		return nil, nil, nil, err
	}
	return course, row, lesson, LearningService.checkSequence(s, id, ch, course)
}

func (*learningService) LaunchScorm(
	s *Scope,
	id, ch, pkg uint64,
	item, origin string,
) (dto.ScormLaunch, error) {
	var out dto.ScormLaunch
	err := s.Tx(func(tx *Scope) error {
		var priorSeconds int64
		var saved *model.CourseScormProgress
		if id != 0 {
			_, _, lesson, err := CourseService.scormLesson(tx, id, ch)
			if err != nil {
				return err
			}
			if pkg != *lesson.ScormPackageID {
				return conflict("课件已更新，请重新加载课程")
			}
			cp := tx.Q.CourseChapterProgress
			chapter, err := cp.Where(cp.EnrollmentID.Eq(id), cp.ChapterID.Eq(ch)).First()
			if err != nil && !missing(err) {
				return err
			}
			out.Review = chapter != nil && chapter.CompletedAt != nil
			sp := tx.Q.CourseScormProgress
			query := sp.Where(sp.EnrollmentID.Eq(id), sp.ChapterID.Eq(ch), sp.PackageID.Eq(pkg))
			if item != "" {
				query = query.Where(sp.ItemID.Eq(item))
			}
			saved, err = query.Order(sp.LastOpenedAt.Desc()).First()
			if err != nil && !missing(err) {
				return err
			}
			if saved != nil {
				item = saved.ItemID
			}
		}
		row, file, e := CourseService.ScormFile(tx, pkg)
		if e != nil {
			return e
		}
		var m scorm.Manifest
		if row.Status != enums.ScormPackageStatusReady ||
			json.Unmarshal([]byte(row.Manifest), &m) != nil ||
			len(m.Items) == 0 {
			return invalid("课件尚未就绪")
		}
		if item == "" {
			item = m.Items[0].ID
		}
		idx := slices.IndexFunc(m.Items, func(i scorm.Item) bool { return i.ID == item })
		if idx < 0 {
			return invalid("学习单元不存在")
		}
		out.Item = item
		if id != 0 {
			now := time.Now()
			sp := tx.Q.CourseScormProgress
			if saved != nil {
				priorSeconds = saved.TotalSeconds
				out.Revision = saved.Revision
				out.Data = json.RawMessage(saved.RuntimeData)
				if !out.Review {
					_, e = sp.Where(sp.ID.Eq(saved.ID)).UpdateSimple(sp.LastOpenedAt.Value(now))
					if e != nil {
						return e
					}
				}
			} else if !out.Review {
				e = sp.Create(&model.CourseScormProgress{
					EnrollmentID: id, ChapterID: ch, PackageID: pkg, ItemID: item,
					Title: m.Items[idx].Title, StartedAt: now, LastOpenedAt: now,
					RuntimeData: "{}", CompletionStatus: enums.ScormCompletionIncomplete, SuccessStatus: enums.ScormSuccessUnknown,
				})
				if e != nil {
					return e
				}
			}
		}
		out.Session, e = scorm.Start(
			scorm.Session{
				PriorSeconds: priorSeconds,
				Origin:       origin,
				User:         s.User,
				Organization: tenant.ID(s.DB),
				Enrollment:   id,
				Chapter:      ch,
				Package:      pkg,
				ItemID:       m.Items[idx].ID,
				Entry:        m.Items[idx].Entry,
				Version:      m.Version,
				ItemCount:    len(m.Items),
				Review:       out.Review,
				Location: storage.Location{
					Provider:  file.StorageType,
					ObjectKey: file.ObjectKey + ".files/",
				},
			},
		)
		if e != nil {
			return e
		}
		out.URL = config.Scorm().PlayerOrigin + "/play/" + out.Session + "/"
		return nil
	})
	return out, err
}

func (*learningService) SaveScorm(
	s *Scope,
	id, ch uint64,
	in dto.ScormSave,
) (dto.StudyResult, error) {
	var out dto.StudyResult
	sess, ok := scorm.Lookup(in.Session)
	if !ok || sess.Review || sess.Enrollment != id || sess.Chapter != ch || sess.User != s.User ||
		sess.Organization != tenant.ID(s.DB) {
		return out, conflict("播放会话已失效，请重新打开课件")
	}
	v, err := scorm.Decode(sess.Version, in.Data)
	if err != nil {
		return out, invalid(err.Error())
	}
	err = s.Tx(func(tx *Scope) error {
		course, enrollment, lesson, e := CourseService.scormLesson(tx, id, ch)
		if e != nil {
			return e
		}
		if *lesson.ScormPackageID != sess.Package {
			return conflict("课件已更新，请重新加载课程")
		}
		sp, p := tx.Q.CourseScormProgress, tx.Q.CourseChapterProgress
		rows, e := sp.Omit(sp.RuntimeData).
			Where(sp.EnrollmentID.Eq(id), sp.ChapterID.Eq(ch), sp.PackageID.Eq(sess.Package)).
			Find()
		if e != nil {
			return e
		}
		idx := slices.IndexFunc(
			rows,
			func(r *model.CourseScormProgress) bool { return r.ItemID == sess.ItemID },
		)
		if idx < 0 {
			return invalid("学习记录不存在")
		}
		row := rows[idx]
		chapter, e := p.Where(p.EnrollmentID.Eq(id), p.ChapterID.Eq(ch)).First()
		if e != nil {
			return e
		}
		out.CourseCompleted = enrollment.CompletedAt != nil
		if row.Revision != in.Revision {
			// A lost response can replay the immediately preceding snapshot.
			if row.Revision > 0 && row.Revision-1 == in.Revision {
				saved, e := sp.Select(sp.RuntimeData).Where(sp.ID.Eq(row.ID)).First()
				if e != nil {
					return e
				}
				if sameScormSnapshot(saved.RuntimeData, string(in.Data)) {
					out.ChapterProgress = chapterProgress(chapter)
					return nil
				}
			}
			return conflict("学习记录已在其他窗口更新，请重新打开课件")
		}
		now := time.Now()
		row.RuntimeData = string(in.Data)
		row.Revision++
		row.CompletionStatus, row.SuccessStatus = v.Completion, v.Success
		row.ScoreRaw, row.ScoreMin, row.ScoreMax, row.ScoreScaled, row.ProgressMeasure = v.Raw, v.Min, v.Max, v.Scaled, v.Measure
		row.TotalSeconds = max(row.TotalSeconds, sess.PriorSeconds+v.Seconds)
		if row.CompletedAt == nil && v.Completion == enums.ScormCompletionCompleted {
			row.CompletedAt = &now
		}
		if row.PassedAt == nil && v.Success == enums.ScormSuccessPassed {
			row.PassedAt = &now
		}
		if _, e = sp.Where(sp.ID.Eq(row.ID)).Select(sp.ALL).Omit(sp.ID, sp.OrganizationID).Updates(row); e != nil {
			return e
		}
		done, passed, failed := sess.ItemCount == len(rows), false, false
		for _, r := range rows {
			done = done && r.CompletionStatus == enums.ScormCompletionCompleted
			passed = passed || r.SuccessStatus == enums.ScormSuccessPassed
			failed = failed || r.SuccessStatus == enums.ScormSuccessFailed
		}
		if done && (lesson.ScormRule == "completed" || passed && !failed) {
			if e = LearningService.completeChapter(tx, course, enrollment, chapter, now, &out); e != nil {
				return e
			}
		}
		out.ChapterProgress = chapterProgress(chapter)
		return nil
	})
	return out, err
}

// PostgreSQL JSONB rewrites key order and whitespace.
func sameScormSnapshot(saved, incoming string) bool {
	if saved == incoming {
		return true
	}
	decode := func(raw string) (any, error) {
		var value any
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.UseNumber()
		err := decoder.Decode(&value)
		return value, err
	}
	stored, err := decode(saved)
	if err != nil {
		return false
	}
	retry, err := decode(incoming)
	return err == nil && reflect.DeepEqual(stored, retry)
}
