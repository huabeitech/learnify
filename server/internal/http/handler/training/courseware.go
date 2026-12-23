package training

import (
	"encoding/json"
	"io"
	"net/http"
	"path"
	"strconv"

	"learnify/server/internal/pkg/httpx"
	tr "learnify/server/internal/services/training"
	"learnify/shared/agentapi"
	cw "learnify/shared/courseware"

	"github.com/gin-gonic/gin"
)

func CoursewareList(c *gin.Context) error {
	before, _ := strconv.ParseUint(c.Query("before"), 10, 64)
	rows, e := newTrainingService(c).Coursewares(before, c.Query("keyword"))
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, rows)
}
func GenerateCourseware(c *gin.Context) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 51<<20)
	form, e := c.MultipartForm()
	var settings cw.Settings
	if e != nil || len(form.File["files"]) > 5 ||
		json.Unmarshal([]byte(c.PostForm("settings")), &settings) != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请检查生成参数和资料大小")
	}
	var files []tr.Material
	for _, h := range form.File["files"] {
		if h.Size > agentapi.MaxInput {
			return httpx.NewError(httpx.CodeInvalidParam, "单份资料最多 10 MiB")
		}
		f, e := h.Open()
		if e != nil {
			return e
		}
		b, e := io.ReadAll(f)
		f.Close()
		if e != nil {
			return e
		}
		files = append(files, tr.Material{Name: h.Filename, Data: b})
	}
	id, e := newTrainingService(c).StartCourseware(settings, files, c.PostForm("key"))
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, gin.H{"id": id})
}

func Courseware(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课件编号无效")
	}
	s := newTrainingService(c)
	var in struct {
		Revision    int        `json:"revision"`
		Restore     int        `json:"restore"`
		Content     cw.Content `json:"content"`
		Page        string     `json:"page"`
		Instruction string     `json:"instruction"`
		Key         string     `json:"key"`
	}
	op := path.Base(c.FullPath())
	var result any
	switch {
	case c.Request.Method == "GET":
		result, e = s.Courseware(id)
	case op == "image":
		data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 5<<20))
		if err != nil {
			return httpx.NewError(httpx.CodeInvalidParam, "图片不能超过 5 MiB")
		}
		result, e = s.CoursewareImage(id, data)
	case op == "cancel" || op == "retry":
		e = s.ControlCourseware(id, op == "cancel")
	default:
		d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
			return httpx.NewError(httpx.CodeInvalidParam, "请检查课件数据")
		}
		switch op {
		case "preview":
			result, e = s.PreviewCourseware(id, in.Content)
		case "snapshot":
			result, e = s.Snapshot(id, in.Revision)
		case "rewrite", "chat":
			e = s.RewritePage(id, in.Revision, in.Page, in.Instruction, in.Key, op == "chat")
		case "package":
			result, e = s.PackCourseware(id, in.Revision)
		case ":id":
			e = s.SaveCourseware(id, in.Revision, in.Content, in.Restore)
		}
	}
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}
