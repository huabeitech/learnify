package services

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/aitask"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"

	"github.com/google/uuid"
	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const courseDocumentBusiness = "course.material"

type conversionResult struct {
	PreviewID uint64 `json:"previewId,omitempty"`
	Error     string `json:"error,omitempty"`
}

func validateDocument(name string, data []byte) error {
	if len(data) == 0 || len(data) > agentapi.MaxInput {
		return invalid("请选择非空文件，大小不超过 10 MiB")
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		if http.DetectContentType(data) == "application/pdf" {
			return nil
		}
	case ".docx":
		if validWord(data) {
			return nil
		}
	}
	return invalid("请选择有效、未加密的 PDF 或 DOCX 文件")
}

func validWord(data []byte) bool {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 4096 {
		return false
	}
	var total uint64
	var document, types bool
	for _, f := range z.File {
		if f.Flags&1 != 0 || f.UncompressedSize64 > 64<<20 ||
			strings.HasSuffix(strings.ToLower(f.Name), "vbaproject.bin") {
			return false
		}
		total += f.UncompressedSize64
		if total > 128<<20 {
			return false
		}
		switch f.Name {
		case "word/document.xml":
			if document || f.UncompressedSize64 == 0 || f.UncompressedSize64 > 16<<20 {
				return false
			}
			document = true
		case "[Content_Types].xml":
			if types || f.UncompressedSize64 > 1<<20 {
				return false
			}
			r, e := f.Open()
			if e != nil {
				return false
			}
			var content struct {
				Parts []struct {
					Name string `xml:"PartName,attr"`
					Type string `xml:"ContentType,attr"`
				} `xml:"Override"`
			}
			e = xml.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&content)
			r.Close()
			if e != nil {
				return false
			}
			for _, part := range content.Parts {
				if part.Name == "/word/document.xml" &&
					part.Type == WordContentType+".main+xml" {
					types = true
				}
			}
		}
	}
	return types && document
}

func (*courseService) UploadDocument(
	s *Scope,
	name string,
	data []byte,
) (dto.CourseDocument, error) {
	var out dto.CourseDocument
	if e := validateDocument(name, data); e != nil {
		return out, e
	}
	var source *model.Attachment
	err := s.Tx(func(tx *Scope) error {
		var e error
		source, e = AttachmentService.Upload(
			tx.DB.Statement.Context,
			tx.Q,
			storage.CourseMaterial,
			name,
			data,
			s.User,
		)
		if e != nil {
			return e
		}
		out = dto.CourseDocument{ID: source.ID, Name: source.Name, Status: "ready"}
		if source.ContentType == WordContentType {
			out.Status = "processing"
			return CourseService.queueDocument(tx, source.ID)
		}
		return nil
	})
	if err != nil && source != nil {
		loc := storage.Location{Provider: source.StorageType, ObjectKey: source.ObjectKey}
		err = errors.Join(err, loc.Delete(context.WithoutCancel(s.DB.Statement.Context)))
	}
	return out, err
}

func (*courseService) queueDocument(s *Scope, id uint64) error {
	key := agentapi.DocumentConvert
	input := strconv.FormatUint(id, 10)
	task := model.AITask{
		Kind:                 key.Kind,
		Version:              key.Version,
		CreatedBy:            s.User,
		BusinessID:           input,
		BusinessType:         courseDocumentBusiness,
		RequestKey:           uuid.NewString(),
		RequestHash:          input,
		RequiredCapabilities: aitask.JSONList([]string{agentapi.CapabilityDOCX}),
		Deadline:             time.Now().Add(30 * time.Minute),
	}
	if e := aitask.Create(s.DB, &task, 2*agentapi.MaxPreview); e != nil {
		return e
	}
	space, e := aitask.Space(s.DB, task.ID)
	if e != nil {
		return e
	}
	if e = aitask.Reference(s.DB, space.ID, id, "inputs/1"); e != nil {
		return e
	}
	l := s.Q.CourseChapter
	_, e = l.Where(l.AttachmentID.Eq(id)).
		UpdateSimple(l.ConvertStatus.Value("processing"), l.ConvertError.Value(""))
	return e
}

// The upload can be previewed before there is a course or chapter. Serialize the
// draft's snapshot of the result and worker completion on the source attachment.
func (*courseService) courseSource(s *Scope, id uint64, exclusive bool) (*model.Attachment, error) {
	prefix, err := storage.CourseMaterial.Prefix(tenant.ID(s.DB))
	if err != nil {
		return nil, err
	}
	a := s.Q.Attachment
	strength := "SHARE"
	if exclusive {
		strength = "UPDATE"
	}
	return a.Clauses(clause.Locking{Strength: strength}).
		Where(a.ID.Eq(id), a.ObjectKey.Like(prefix+"%"), a.ContentType.In("application/pdf", WordContentType)).
		First()
}

func (*courseService) documentState(
	s *Scope,
	source *model.Attachment,
) (dto.CourseDocument, uint64, error) {
	out := dto.CourseDocument{ID: source.ID, Name: source.Name, Status: "ready"}
	if source.ContentType == "application/pdf" {
		return out, source.ID, nil
	}
	a := s.Q.AITask
	t, e := a.Where(a.BusinessType.Eq(courseDocumentBusiness), a.BusinessID.Eq(strconv.FormatUint(source.ID, 10)), a.Kind.Eq(agentapi.DocumentConvert.Kind)).
		Order(a.ID.Desc()).
		First()
	if e != nil {
		return out, 0, e
	}
	var result conversionResult
	if e = json.Unmarshal([]byte(t.Result), &result); e != nil {
		return out, 0, e
	}
	switch {
	case t.Status == model.AISucceeded && result.PreviewID != 0:
		return out, result.PreviewID, nil
	case t.Status.Active() && t.Deadline.After(time.Now()):
		out.Status = "processing"
	default:
		out.Status = "failed"
		out.Error = result.Error
		if out.Error == "" {
			out.Error = "预览生成超时或失败，请重试。"
		}
	}
	return out, 0, nil
}

func (*courseService) Document(
	s *Scope,
	id uint64,
	retry bool,
) (dto.CourseDocument, error) {
	var out dto.CourseDocument
	err := s.Tx(func(tx *Scope) error {
		source, e := CourseService.courseSource(tx, id, retry)
		if e != nil {
			return e
		}
		out, _, e = CourseService.documentState(tx, source)
		if e != nil {
			return e
		}
		if !retry {
			if out.Status == "processing" && time.Since(source.CreatedAt) > 5*time.Second {
				workers, err := aitask.Available(tx.DB, agentapi.DocumentConvert)
				if err == nil && !workers.Supports(agentapi.CapabilityDOCX) {
					out.Hint = "正在等待文档转换服务上线，可先保存草稿。"
				}
			}
			return nil
		}
		if out.Status != "failed" {
			return conflict("只有转换失败的文档可以重试")
		}
		out.Status = "processing"
		out.Error = ""
		return CourseService.queueDocument(tx, id)
	})
	return out, err
}

func (*courseService) DocumentFile(
	s *Scope,
	id uint64,
	original bool,
) (*model.Attachment, error) {
	source, e := CourseService.courseSource(s, id, false)
	if e != nil || original || source.ContentType == "application/pdf" {
		return source, e
	}
	_, preview, e := CourseService.documentState(s, source)
	if e != nil {
		return nil, e
	}
	if preview == 0 {
		return nil, conflict("预览尚未生成")
	}
	a := s.Q.Attachment
	return a.Where(a.ID.Eq(preview), a.ContentType.Eq("application/pdf")).First()
}

func CoursePreviewPath(attempt int) string { return fmt.Sprintf("assets/preview-%d.pdf", attempt) }

func CourseDocumentTask() aitask.Definition {
	return aitask.Definition{
		Authorize: func(tx *gorm.DB, t *model.AITask) error {
			return CheckPermission(tx, t.CreatedBy, constant.PermissionCourseManage)
		},
		Project: projectDocument,
	}
}

func projectDocument(tx *gorm.DB, t *model.AITask, o aitask.Outcome) (time.Time, error) {
	if t.Status.Active() {
		return time.Time{}, nil
	}
	id, e := strconv.ParseUint(t.BusinessID, 10, 64)
	if e != nil || t.BusinessType != courseDocumentBusiness {
		return time.Time{}, aitask.ErrConflict
	}
	s := NewScope(tx, t.CreatedBy)
	source, e := CourseService.courseSource(s, id, true)
	if e != nil {
		return time.Time{}, e
	}
	a := s.Q.AITask
	newer, e := a.Where(a.BusinessType.Eq(t.BusinessType), a.BusinessID.Eq(t.BusinessID), a.ID.Gt(t.ID)).
		Count()
	if e != nil || newer != 0 {
		return time.Time{}, e
	}
	result := conversionResult{Error: o.Message}
	status := "failed"
	if t.Status == model.AISucceeded {
		space, e := aitask.Space(tx, t.ID)
		if e != nil {
			return time.Time{}, e
		}
		f := s.Q.AIWorkspaceFile
		asset, e := f.Where(f.WorkspaceID.Eq(space.ID), f.Path.Eq(CoursePreviewPath(t.Attempt))).
			First()
		if e != nil {
			return time.Time{}, e
		}
		ids, e := aitask.Adopt(tx, t.ID, []string{asset.Operation})
		if e != nil {
			return time.Time{}, e
		}
		result.PreviewID = ids[asset.Operation]
		file := s.Q.Attachment
		name := strings.TrimSuffix(source.Name, filepath.Ext(source.Name)) + ".pdf"
		if _, e = file.Where(file.ID.Eq(result.PreviewID)).UpdateSimple(file.Name.Value(name)); e != nil {
			return time.Time{}, e
		}
		status = "ready"
	}
	b, _ := json.Marshal(result)
	t.Result = string(b)
	l := s.Q.CourseChapter
	_, e = s.Q.CourseChapter.Where(l.AttachmentID.Eq(id)).
		UpdateSimple(l.ConvertStatus.Value(status), l.ConvertError.Value(result.Error), l.PreviewAttachmentID.Value(result.PreviewID))
	return time.Time{}, e
}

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
			source, e := CourseService.courseSource(tx, file.ID, true)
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
			state, preview, e := CourseService.documentState(tx, source)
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
