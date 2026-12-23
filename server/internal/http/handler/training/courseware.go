package training

import (
	"encoding/json"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"

	"learnify/server/internal/pkg/httpx"
	tr "learnify/server/internal/services/training"
	"learnify/shared/agentapi"
	cw "learnify/shared/courseware"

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
func readMaterials(c *gin.Context) ([]tr.Material, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 51<<20)
	form, e := c.MultipartForm()

	if e != nil || len(form.File["files"]) > 5 {
		return nil, httpx.NewError(httpx.CodeInvalidParam, "请检查生成参数和资料大小")
	}
	var files []tr.Material
	for _, h := range form.File["files"] {
		if h.Size > agentapi.MaxInput {
			return nil, httpx.NewError(httpx.CodeInvalidParam, "单份资料最多 10 MiB")
		}
		f, e := h.Open()
		if e != nil {
			return nil, e
		}
		b, e := io.ReadAll(f)
		f.Close()
		if e != nil {
			return nil, e
		}
		files = append(files, tr.Material{Name: h.Filename, Data: b})
	}
	return files, nil
}
func GenerateCourseware(c *gin.Context) error {
	files, e := readMaterials(c)
	if e != nil {
		return e
	}
	var settings cw.Settings
	if json.Unmarshal([]byte(c.PostForm("settings")), &settings) != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请检查生成参数")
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
		Focus       string     `json:"focus"`
		Name        string     `json:"name"`
		Instruction string     `json:"instruction"`
		Key         string     `json:"key"`
	}
	op := path.Base(c.FullPath())
	var result any
	var files []tr.Material
	switch {
	case c.Request.Method == "GET":
		result, e = s.Courseware(id)
	case c.Request.Method == "DELETE":
		e = s.DeleteCourseware(id)
	case op == "cancel" || op == "retry":
		e = s.ControlCourseware(id, op == "cancel")
	default:
		var body io.Reader = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
		if op == "chat" && c.ContentType() == "multipart/form-data" {
			files, e = readMaterials(c)
			if e != nil {
				return e
			}
			body = strings.NewReader(c.PostForm("message"))
		}
		d := json.NewDecoder(body)
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
			return httpx.NewError(httpx.CodeInvalidParam, "请检查课件数据")
		}
		switch op {
		case "preview":
			result, e = s.PreviewCourseware(id, in.Content)
		case "snapshot":
			result, e = s.Snapshot(id, in.Revision)
		case "chat":
			e = s.ChatCourseware(id, in.Revision, in.Focus, in.Instruction, in.Key, files)
		case "rename":
			e = s.RenameCourseware(id, in.Name)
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
