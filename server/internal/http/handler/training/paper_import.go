package training

import (
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/logging"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
	"learnify/server/internal/services"
	"learnify/shared/paperimport"
)

func paperImportScope(c *gin.Context) *services.Scope {
	s := trainingScope(c)
	return services.NewScope(s.DB.WithContext(logging.PrivateSQL(c.Request.Context())), s.User)
}

func importUpload(h *multipart.FileHeader) (paperimport.File, error) {
	if h.Size > 10<<20 || h.Filename == paperimport.PastedName {
		return paperimport.File{}, httpx.NewError(
			httpx.CodeInvalidParam,
			"请选择 10 MiB 以内的 DOCX 或 PDF",
		)
	}
	r, err := h.Open()
	if err != nil {
		return paperimport.File{}, err
	}
	defer func() { _ = r.Close() }()
	data, err := io.ReadAll(io.LimitReader(r, (10<<20)+1))
	return paperimport.File{Name: h.Filename, Data: data}, err
}

func SubmitPaperImport(c *gin.Context) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 52<<20)
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请提交有效的试卷文件或文本")
	}
	form := c.Request.MultipartForm
	if len(form.File["files"]) > 10 || len(form.Value["text"]) > 1 || len(form.File) > 1 ||
		(len(form.File) == 1 && len(form.File["files"]) == 0) {
		return httpx.NewError(httpx.CodeInvalidParam, "请一次上传最多 10 份资料")
	}
	var files []paperimport.File
	for _, h := range form.File["files"] {
		f, e := importUpload(h)
		if e != nil {
			return e
		}
		files = append(files, f)
	}
	if text := c.PostForm("text"); strings.TrimSpace(text) != "" {
		files = append(files, paperimport.File{Name: paperimport.PastedName, Data: []byte(text)})
	}
	id, e := services.PaperService.SubmitImport(
		paperImportScope(c),
		c.PostForm("requestKey"),
		files...)
	if e != nil {
		return e
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, id)
}

func PaperImports(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, e := query.Page()
	if e != nil {
		return e
	}
	var id uint64
	if e = query.ReadFilters(params.Filter("id", &id, params.PositiveUint64("任务 ID 无效"))); e != nil {
		return e
	}
	scope := paperImportScope(c)
	data, e := services.PaperService.Imports(
		scope,
		page,
		query.Get("keyword"),
		query.Get("status"),
		id,
	)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, data)
}

func PaperImport(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "任务 ID 无效")
	}
	scope := paperImportScope(c)
	data, e := services.PaperService.Import(scope, id)
	if e != nil {
		return e
	}
	c.Header("Cache-Control", "no-store")
	images, e := renders.ImportImages(
		scope.DB,
		scope.User,
		id,
		services.PaperAssetRefs(data.Draft, true),
	)
	if e != nil {
		return e
	}
	if raw, ok := c.GetQuery("previewRevision"); ok {
		rev, err := strconv.Atoi(raw)
		if err != nil || rev < 1 {
			return httpx.NewError(httpx.CodeInvalidParam, "草稿版本无效")
		}
		if data.Revision != rev || data.Status != "review" {
			return httpx.NewError(httpx.CodeConflict, "草稿已变化，请重新打开校对稿")
		}
		questions := make(map[string]dto.Question)
		for _, it := range data.Draft.Items {
			if it.Excluded {
				continue
			}
			questions[it.Key] = it.Question
		}
		rendered, err := renders.QuestionViewWithImages(c.Request.Context(), questions, images)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, rendered)
	}
	return httpx.WriteJSON(c, struct {
		dto.PaperImportDetail
		Images map[string]string `json:"images,omitempty"`
	}{data, images})
}

func PaperImportSource(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "任务 ID 无效")
	}
	file, e := services.PaperService.ImportFile(paperImportScope(c), id, c.Query("source"))
	if e != nil {
		return e
	}
	kind := "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	if file.Name == paperimport.PastedName {
		kind = "text/plain; charset=utf-8"
	} else if strings.EqualFold(filepath.Ext(file.Name), ".pdf") {
		kind = "application/pdf"
	}
	c.Header("Cache-Control", "private, no-store")
	c.Header(
		"Content-Disposition",
		mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}),
	)
	return httpx.WriteData(c, 200, kind, file.Data)
}

func SavePaperImport(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "任务 ID 无效")
	}
	var in struct {
		Revision int                  `json:"revision"`
		Order    []string             `json:"order"`
		Draft    dto.PaperImportDraft `json:"draft"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<20)
	if e = params.ReadJSON(c, &in); e != nil {
		return e
	}
	data, e := services.PaperService.SaveImport(
		paperImportScope(c),
		id,
		in.Revision,
		in.Draft,
		in.Order,
	)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, data)
}

func RetryPaperImport(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "任务 ID 无效")
	}
	if e = services.PaperService.RetryImport(paperImportScope(c), id, c.Query("ignoreUnreadable") == "true"); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}

func PublishPaperImport(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "任务 ID 无效")
	}
	var in struct {
		Revision int `json:"revision"`
	}
	if e = params.ReadJSON(c, &in); e != nil {
		return e
	}
	data, e := services.PaperService.PublishImport(paperImportScope(c), id, in.Revision)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, data)
}

func PaperImportItems(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "任务 ID 无效")
	}
	query := params.NewQueryParams(c)
	page, e := query.Page()
	if e != nil {
		return e
	}
	pending, e := strconv.ParseBool(c.DefaultQuery("pending", "false"))
	if e != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "待处理筛选无效")
	}
	result, e := services.PaperService.PageImportItems(paperImportScope(c), id, page, pending)
	if e != nil {
		return e
	}
	c.Header("Cache-Control", "no-store")
	return httpx.WriteJSON(c, result)
}
