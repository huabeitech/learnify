package training

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/task"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func SubmitImport(c *gin.Context) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 11<<20)
	f, e := c.FormFile("file")
	if e != nil || !strings.EqualFold(filepath.Ext(f.Filename), ".xlsx") || f.Size > 10<<20 {
		return httpx.NewError(httpx.CodeInvalidParam, "请选择 10 MiB 以内的 .xlsx 文件")
	}
	key, e := uuid.Parse(c.Request.FormValue("requestKey"))
	if e != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "提交标识无效")
	}
	r, e := f.Open()
	if e != nil {
		return e
	}
	defer r.Close()
	data, e := io.ReadAll(r)
	if e != nil {
		return e
	}
	s := trainingScope(c)
	id, e := task.Submit(s.DB, task.Questions, s.User, key.String(), f.Filename, "{}", data)
	if e != nil {
		return e
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, id)
}

func Imports(c *gin.Context) error {
	s := trainingScope(c)
	rows, err := task.ListImports(s.DB, task.Questions, s.User)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, rows)
}

const excelType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func ImportTemplate(c *gin.Context) error {
	b, e := task.Workbook(task.Questions, nil, false)
	if e != nil {
		return e
	}
	c.Data(200, excelType, b)
	return nil
}

func ImportReport(c *gin.Context) error {
	s := trainingScope(c)
	taskID, _ := httpx.GetPathUint64(c, "id")
	b, e := task.Report(s.DB, task.Questions, s.User, taskID)
	if e != nil {
		return e
	}
	c.Data(200, excelType, b)
	return nil
}
