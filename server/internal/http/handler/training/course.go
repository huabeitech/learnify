package training

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	tr "learnify/server/internal/services/training"
	"learnify/server/internal/storage"
)

func Courses(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	var categoryID *uint64
	if raw, ok := c.GetQuery("categoryId"); ok {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return httpx.NewError(httpx.CodeInvalidParam, "课程分类 ID 无效")
		}
		categoryID = &id
	}
	courses, err := tr.TrainingService.Courses(
		trainingScope(c),
		page,
		c.Query("keyword"),
		c.Query("status"),
		categoryID,
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, courses)
}

func Course(c *gin.Context) error {
	courseID, _ := httpx.GetPathUint64(c, "id")
	if courseID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程 ID 无效")
	}
	course, err := tr.TrainingService.Course(trainingScope(c), courseID)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, course)
}

func DeleteCourse(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程 ID 无效")
	}
	if err = tr.TrainingService.DeleteCourse(trainingScope(c), id); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func CreateCourse(c *gin.Context) error {
	return saveCourseDraft(c, 0, http.StatusCreated)
}

func PublishCourse(c *gin.Context) error {
	return applyCourseDraft(c, tr.TrainingService.PublishCourse)
}

func DiscardCourseDraft(c *gin.Context) error {
	return applyCourseDraft(c, tr.TrainingService.DiscardCourseDraft)
}

func applyCourseDraft(c *gin.Context, apply func(*tr.Scope, uint64, time.Time) error) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程 ID 无效")
	}
	var in struct {
		UpdatedAt time.Time `json:"updatedAt"`
	}
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := apply(trainingScope(c), id, in.UpdatedAt); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func EditableCourse(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程 ID 无效")
	}
	draft, err := tr.TrainingService.EditableCourse(trainingScope(c), id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, draft)
}

func SaveCourseDraft(c *gin.Context) error {
	courseID, _ := httpx.GetPathUint64(c, "id")
	if courseID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程 ID 无效")
	}
	return saveCourseDraft(c, courseID, http.StatusOK)
}

func saveCourseDraft(c *gin.Context, courseID uint64, status int) error {
	scope := trainingScope(c)
	request := c.Request
	if mediaType, _, _ := mime.ParseMediaType(request.Header.Get("Content-Type")); mediaType != "multipart/form-data" {
		var in dto.CourseDraftInput
		if err := params.ReadJSON(c, (*courseDraftJSON)(&in)); err != nil {
			return err
		}
		saved, err := tr.TrainingService.SaveCourseDraft(scope, courseID, in, nil, nil)
		if err != nil {
			return err
		}
		return httpx.WriteHTTPStatusJSON(c, status, saved)
	}
	request.Body = http.MaxBytesReader(c.Writer, request.Body, 64<<20)
	if err := request.ParseMultipartForm(1 << 20); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "上传格式无效或超过 64 MiB")
	}
	form := request.MultipartForm
	defer form.RemoveAll()
	var draft dto.CourseDraftInput
	fields := form.Value["draft"]
	if len(fields) != 1 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程保存参数无效")
	}
	decoder := json.NewDecoder(strings.NewReader(fields[0]))
	decoder.DisallowUnknownFields()
	if err := params.DecodeJSON(decoder, &draft); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "课程保存参数无效")
	}
	uploads := make(map[string]tr.CoursePDFUpload, len(form.File))
	var cover []byte
	for key, files := range form.File {
		limit := int64(10 << 20)
		if key == "cover" {
			limit = tr.MaxCoverBytes
		} else if !strings.HasPrefix(key, "pdf-") {
			return httpx.NewError(httpx.CodeInvalidParam, "未知的课程上传字段")
		}
		if len(files) != 1 || files[0].Size == 0 || files[0].Size > limit {
			if key == "cover" {
				return httpx.NewError(httpx.CodeInvalidParam, "请选择 5 MiB 以内的封面图片")
			}
			return httpx.NewError(httpx.CodeInvalidParam, "PDF 上传参数无效，单个文件不得超过 10 MiB")
		}
		file, err := files[0].Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(file, limit+1))
		file.Close()
		if err != nil {
			return err
		}
		if key == "cover" {
			cover = data
			continue
		}
		uploads[key] = tr.CoursePDFUpload{Name: files[0].Filename, Data: data}
	}
	saved, err := tr.TrainingService.SaveCourseDraft(scope, courseID, draft, uploads, cover)
	if err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, status, saved)
}

type courseDraftJSON dto.CourseDraftInput

func (draft *courseDraftJSON) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*dto.CourseDraftInput)(draft))
}

func CourseCover(c *gin.Context) error {
	file, err := tr.TrainingService.OpenCourseCover(trainingScope(c), c.Param("id"))
	if err != nil {
		return err
	}
	defer file.Close()
	c.Writer.Header().Set("Cache-Control", "private, no-store")
	c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
	return httpx.Stream(c, http.StatusOK, "image/jpeg", file)
}

func CoursePDF(c *gin.Context) error {
	lessonID, _ := httpx.GetPathUint64(c, "id")
	if lessonID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "章节 ID 无效")
	}
	file, err := tr.TrainingService.CoursePDF(trainingScope(c), lessonID)
	if err != nil {
		return err
	}
	return streamCourseFile(c, file)
}

func streamCourseFile(c *gin.Context, file *model.Attachment) error {
	location := storage.Location{Provider: file.StorageType, ObjectKey: file.ObjectKey}
	content, err := location.OpenSeekable(c.Request.Context())
	if err != nil {
		return err
	}
	defer content.Close()
	h := c.Writer.Header()
	h.Set("Cache-Control", "private, no-cache, must-revalidate")
	h.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256([]byte(file.ObjectKey))))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Type", file.ContentType)
	h.Set(
		"Content-Disposition",
		mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}),
	)
	// A single range covers PDF.js. Avoid unbounded seeks for multipart ranges.
	if strings.Contains(c.GetHeader("Range"), ",") {
		c.Request.Header.Del("Range")
	}
	http.ServeContent(c.Writer, c.Request, file.Name, time.Time{}, content)
	return nil
}

func SetCourseListed(c *gin.Context) error {
	var in struct {
		Listed *bool `json:"listed"`
	}
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if in.Listed == nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请指定上架状态")
	}
	id, _ := httpx.GetPathUint64(c, "id")
	if err := tr.TrainingService.SetCourseListed(trainingScope(c), id, *in.Listed); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func UploadCourseDocument(c *gin.Context) error {
	r := c.Request
	r.Body = http.MaxBytesReader(c.Writer, r.Body, 11<<20)
	f, h, e := r.FormFile("file")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if e != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请选择 10 MiB 以内的 PDF 或 DOCX 文件")
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, (10<<20)+1))
	if e != nil {
		return e
	}
	state, e := tr.TrainingService.UploadCourseDocument(trainingScope(c), h.Filename, data)
	if e != nil {
		return e
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, state)
}

func CourseDocument(c *gin.Context) error      { return courseDocumentState(c, false) }
func RetryCourseDocument(c *gin.Context) error { return courseDocumentState(c, true) }
func courseDocumentState(c *gin.Context, retry bool) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "文档 ID 无效")
	}
	state, e := tr.TrainingService.CourseDocument(trainingScope(c), id, retry)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, state)
}

func CourseDocumentPDF(c *gin.Context) error    { return courseDocumentFile(c, false) }
func CourseDocumentSource(c *gin.Context) error { return courseDocumentFile(c, true) }
func courseDocumentFile(c *gin.Context, original bool) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "文档 ID 无效")
	}
	file, e := tr.TrainingService.CourseDocumentFile(trainingScope(c), id, original)
	if e != nil {
		return e
	}
	return streamCourseFile(c, file)
}
