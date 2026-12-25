package training

import (
	"net/http"
	"path"
	"strconv"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	tr "learnify/server/internal/services/training"

	"github.com/gin-gonic/gin"
)

func QuestionStudios(c *gin.Context) error {
	if c.Request.Method == http.MethodPost {
		return httpx.NewError(httpx.CodeConflict, "AI 出题服务暂不可用")
	}
	s := newPaperImportService(c)
	page, e := params.NewQueryParams(c).Page()
	if e != nil {
		return e
	}
	data, e := s.Studios(page)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, data)
}

func QuestionStudio(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "出题记录编号无效")
	}
	s := newPaperImportService(c)
	if c.Request.Method == "GET" {
		rev, e := strconv.Atoi(c.DefaultQuery("revision", "0"))
		if e != nil || rev < 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "版本无效")
		}
		v, e := s.Studio(id, rev)
		if e != nil {
			return e
		}
		return httpx.WriteJSON(c, v)
	}
	if path.Base(c.FullPath()) == "cancel" {
		return httpx.NewError(httpx.CodeConflict, "没有正在执行的出题任务")
	}
	var action tr.StudioAction
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
	if c.ShouldBindJSON(&action) != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请检查操作内容")
	}
	if e = s.StudioAction(id, path.Base(c.FullPath()), action); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}
