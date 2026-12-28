package training

import (
	"encoding/json"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/shared/agentapi"

	"github.com/gin-gonic/gin"
)

func CoursewareList(c *gin.Context) error {
	before, _ := strconv.ParseUint(c.Query("before"), 10, 64)
	rows, e := services.CoursewareService.List(trainingScope(c), before)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, rows)
}
func readMaterials(c *gin.Context) ([]services.Material, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 51<<20)
	form, e := c.MultipartForm()

	if e != nil || len(form.File["files"]) > 5 {
		return nil, httpx.NewError(httpx.CodeInvalidParam, "请检查生成参数和资料大小")
	}
	var files []services.Material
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
		files = append(files, services.Material{Name: h.Filename, Data: b})
	}
	return files, nil
}
func GenerateCourseware(c *gin.Context) error {
	files, e := readMaterials(c)
	if e != nil {
		return e
	}
	var restart uint64
	var keep []uint64
	if v := c.PostForm("restart"); v != "" {
		if restart, e = strconv.ParseUint(v, 10, 64); e != nil || restart == 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "课件编号无效")
		}
		for _, raw := range c.PostFormArray("keep") {
			id, e := strconv.ParseUint(raw, 10, 64)
			if e != nil || len(keep) >= 5 {
				return httpx.NewError(httpx.CodeInvalidParam, "资料编号无效")
			}
			keep = append(keep, id)
		}
	}
	id, e := services.CoursewareService.Start(
		trainingScope(c),
		restart,
		keep,
		c.PostForm("prompt"),
		files,
		c.PostForm("key"),
	)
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
	if c.Request.Method == "GET" && c.Query("activity") != "" {
		return streamActivity(c, id, false)
	}
	s := trainingScope(c)
	var in struct {
		BaseRevision *int   `json:"baseRevision"`
		TurnID       uint64 `json:"turnId"`
		DraftID      uint64 `json:"draftId"`
		Revision     int    `json:"revision"`
		Name         string `json:"name"`
		Instruction  string `json:"instruction"`
		Key          string `json:"key"`
	}
	op := path.Base(c.FullPath())
	var result any
	var files []services.Material
	switch {
	case c.Request.Method == "GET":
		result, e = services.CoursewareService.Get(s, id)
	case c.Request.Method == "DELETE":
		e = services.CoursewareService.Delete(s, id)
	case op == "cancel":
		e = services.CoursewareService.Cancel(s, id)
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
			result, e = services.CoursewareService.Preview(s, id, in.Revision, in.DraftID)
		case "chat":
			e = services.CoursewareService.Chat(s,
				id,
				in.Revision,
				in.Instruction,
				in.Key,
				in.BaseRevision, in.TurnID,
				files,
			)
		case "rename":
			e = services.CoursewareService.Rename(s, id, in.Name)
		case "package":
			result, e = services.CoursewareService.Pack(s, id, in.Revision)
		}
	}
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}
