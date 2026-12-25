package training

import (
	"encoding/json"
	"io"
	"net/http"
	"path"
	"strconv"

	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

func CoursewareList(c *gin.Context) error {
	before, _ := strconv.ParseUint(c.Query("before"), 10, 64)
	rows, e := newTrainingService(c).Coursewares(before)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, rows)
}

func GenerateCourseware(*gin.Context) error {
	return httpx.NewError(httpx.CodeConflict, "AI 课件生成服务暂不可用")
}

func Courseware(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课件编号无效")
	}
	s := newTrainingService(c)
	var in struct {
		DraftID  uint64 `json:"draftId"`
		Revision int    `json:"revision"`
		Name     string `json:"name"`
	}
	op := path.Base(c.FullPath())
	var result any

	switch {
	case c.Request.Method == "GET":
		result, e = s.Courseware(id)
	case c.Request.Method == "DELETE":
		e = s.DeleteCourseware(id)
	case op == "cancel":
		return httpx.NewError(httpx.CodeConflict, "没有正在执行的课件生成任务")
	case op == "chat":
		return GenerateCourseware(c)
	default:
		d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
			return httpx.NewError(httpx.CodeInvalidParam, "请检查课件数据")
		}
		switch op {
		case "preview":
			result, e = s.PreviewCourseware(id, in.Revision, in.DraftID)
		case "rename":
			e = s.RenameCourseware(id, in.Name)
		case "package":
			result, e = s.PackCourseware(id, in.Revision)
		}
	}
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}
