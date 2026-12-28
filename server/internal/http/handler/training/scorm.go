package training

import (
	"learnify/server/internal/services"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/config"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
)

func ScormOptions(c *gin.Context) error {
	cfg := config.Scorm()
	return httpx.WriteJSON(
		c,
		gin.H{"enabled": cfg.PlayerOrigin != "", "maxUploadMB": cfg.MaxUploadMB},
	)
}
func UploadScorm(c *gin.Context) error {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		(config.Scorm().MaxUploadMB+1)<<20,
	)
	h, e := c.FormFile("file")
	if e != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请选择符合大小限制的 ZIP 文件")
	}
	out, e := services.CourseService.UploadScorm(trainingScope(c), h)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, out)
}
func ScormPackage(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课件参数无效")
	}
	s := trainingScope(c)
	if strings.HasSuffix(c.FullPath(), "/source") {
		_, file, e := services.CourseService.ScormFile(s, id)
		if e != nil {
			return e
		}
		return streamCourseFile(c, file)
	}
	out, e := services.CourseService.ScormInfo(s, id, c.Request.Method == "POST")
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, out)
}
func LaunchScorm(c *gin.Context) error {
	var in struct {
		Package uint64 `json:"packageId"`
		Item    string `json:"item"`
		Origin  string `json:"origin"`
	}
	if e := params.ReadJSON(c, &in); e != nil {
		return e
	}
	app, err := url.Parse(in.Origin)
	player, _ := url.Parse(config.Scorm().PlayerOrigin)
	if err != nil || app.Hostname() == "" || app.User != nil ||
		app.Scheme != "https" && app.Scheme != "http" ||
		app.Scheme+"://"+app.Host != in.Origin ||
		strings.ContainsAny(in.Origin, ";* ") ||
		strings.EqualFold(app.Hostname(), player.Hostname()) {
		return httpx.NewError(httpx.CodeInvalidParam, "课件必须使用独立域名")
	}
	var id, ch uint64
	if c.Param("chapter") != "" {
		id, ch, err = chapterIDs(c)
		if err != nil {
			return err
		}
	} else {
		in.Package, err = httpx.GetPathUint64(c, "id")
		if err != nil || in.Package == 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "课件参数无效")
		}
	}
	out, e := services.LearningService.LaunchScorm(
		trainingScope(c),
		id,
		ch,
		in.Package,
		in.Item,
		in.Origin,
	)
	if e != nil {
		return e
	}
	c.Header("Cache-Control", "no-store")
	return httpx.WriteJSON(c, out)
}
func SaveScorm(c *gin.Context) error {
	id, ch, e := chapterIDs(c)
	if e != nil {
		return e
	}
	var in dto.ScormSave
	if e = params.ReadJSON(c, &in); e != nil {
		return e
	}
	out, e := services.LearningService.SaveScorm(trainingScope(c), id, ch, in)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, out)
}
