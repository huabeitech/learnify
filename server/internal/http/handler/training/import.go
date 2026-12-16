package training

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/task"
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
	s := newTrainingService(c)
	id, e := task.Submit(s.DB, task.Questions, s.User, key.String(), f.Filename, "{}", data)
	if e != nil {
		return e
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, id)
}

type importRecord struct {
	Expired   bool      `json:"expired"`
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Total     int       `json:"total"`
	Success   int       `json:"success"`
	Failed    int       `json:"failed"`
	Error     string    `json:"error"`
	CreatedAt time.Time `json:"createdAt"`
}

func Imports(c *gin.Context) error {
	s := newTrainingService(c)
	q := s.Q.ImportTask
	rows, e := q.Where(q.Kind.Eq(task.Questions.Kind), q.CreatedBy.Eq(s.User)).
		Order(q.ID.Desc()).
		Find()
	if e != nil {
		return e
	}
	out := make([]importRecord, 0, len(rows))
	for _, r := range rows {
		out = append(
			out,
			importRecord{
				r.ExpiresAt != nil && !r.ExpiresAt.After(time.Now()),
				r.ID,
				r.SourceFileName,
				r.Status,
				r.TotalCount,
				r.SuccessCount,
				r.FailureCount,
				r.ErrorMessage,
				r.CreatedAt,
			},
		)
	}
	return httpx.WriteJSON(c, out)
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
	s := newTrainingService(c)
	q := s.Q.ImportTask
	taskID, _ := httpx.GetPathUint64(c, "id")
	t, e := q.Where(q.ID.Eq(taskID), q.CreatedBy.Eq(s.User), q.Kind.Eq(task.Questions.Kind)).First()
	if e != nil {
		return e
	}
	if t.ExpiresAt != nil && !t.ExpiresAt.After(time.Now()) {
		return httpx.NewError(httpx.CodeNotFound, "失败文件已过期")
	}
	b, e := task.Report(s.DB, t, task.Questions)
	if e != nil {
		return e
	}
	c.Data(200, excelType, b)
	return nil
}
