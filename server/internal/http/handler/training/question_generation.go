package training

import (
	"encoding/json"
	"net/http"
	"path"
	"strconv"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func QuestionStudios(c *gin.Context) error {
	s := paperImportScope(c)
	if c.Request.Method == "GET" {
		page, e := params.NewQueryParams(c).Page()
		if e != nil {
			return e
		}
		data, e := services.QuestionService.Studios(s, page)
		if e != nil {
			return e
		}
		return httpx.WriteJSON(c, data)
	}
	files, e := readMaterials(c)
	if e != nil {
		return e
	}
	var req services.StudioRequest
	if json.Unmarshal([]byte(c.PostForm("message")), &req) != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请检查出题要求")
	}
	id, e := services.QuestionService.Generate(s, req, files)
	if e != nil {
		return e
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, gin.H{"id": id})
}

func QuestionStudio(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "出题记录编号无效")
	}
	if c.Request.Method == "GET" && c.Query("activity") != "" {
		return streamActivity(c, id, true)
	}
	s := paperImportScope(c)
	if c.Request.Method == "GET" {
		rev, e := strconv.Atoi(c.DefaultQuery("revision", "0"))
		if e != nil || rev < 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "版本无效")
		}
		v, e := services.QuestionService.Studio(s, id, rev)
		if e != nil {
			return e
		}
		questions := v.PreviewQuestions()
		preview, err := renders.QuestionView(c.Request.Context(), questions)
		if err != nil {
			return err
		}
		v.Edits = nil
		return httpx.WriteJSON(c, struct {
			services.StudioView
			Preview  json.RawMessage `json:"preview"`
			Editable []dto.Question  `json:"editable"`
		}{v, preview, questions})
	}
	if path.Base(c.FullPath()) == "cancel" {
		if e = services.QuestionService.Cancel(s, id); e != nil {
			return e
		}
		return httpx.WriteJSON(c, nil)
	}
	var action services.StudioAction
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
	if c.ShouldBindJSON(&action) != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请检查操作内容")
	}
	if e = services.QuestionService.StudioAction(s, id, path.Base(c.FullPath()), action); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}
