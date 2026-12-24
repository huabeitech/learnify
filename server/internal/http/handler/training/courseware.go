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
	id, e := newTrainingService(
		c,
	).StartCourseware(restart, keep, c.PostForm("prompt"), files, c.PostForm("key"))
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
		Ask         bool   `json:"ask"`
		ProposalID  uint64 `json:"proposalId"`
		Decision    string `json:"decision"`
		Revision    int    `json:"revision"`
		Restore     int    `json:"restore"`
		Name        string `json:"name"`
		Instruction string `json:"instruction"`
		Key         string `json:"key"`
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
			result, e = s.PreviewCourseware(id, in.Revision, in.ProposalID)
		case "chat":
			e = s.ChatCourseware(
				id,
				in.Revision,
				in.Instruction,
				in.Key,
				in.Ask,
				files,
			)
		case "decision":
			if in.Decision != "accept" && in.Decision != "discard" {
				return httpx.NewError(httpx.CodeInvalidParam, "请选择采用或放弃修改")
			}
			e = s.DecideCourseware(id, in.Revision, in.ProposalID, in.Decision == "accept")
		case "rename":
			e = s.RenameCourseware(id, in.Name)
		case "package":
			result, e = s.PackCourseware(id, in.Revision)
		case ":id":
			e = s.RestoreCourseware(id, in.Revision, in.Restore)
		}
	}
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}
