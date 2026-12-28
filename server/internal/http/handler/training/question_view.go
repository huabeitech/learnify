package training

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/pkg/questioncontent/view"
	"learnify/server/internal/renders"
	"learnify/server/internal/services"
	questioncontent "learnify/shared/question/content"
)

func QuestionStyles(c *gin.Context) error {
	return httpx.WriteData(c, http.StatusOK, "text/css; charset=utf-8", []byte(view.Stylesheet()))
}

func QuestionMathFont(c *gin.Context) error {
	data, err := view.MathFont(c.Param("name"))
	if err != nil {
		return httpx.NewError(httpx.CodeNotFound, "字体不存在")
	}
	return httpx.WriteData(c, http.StatusOK, "font/woff2", data)
}

func QuestionSource(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	q, err := services.QuestionService.Source(trainingScope(c), id)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	images, err := renders.PublishedImages(
		c.Request.Context(),
		services.PaperAssetRefs(
			dto.PaperImportDraft{Items: []dto.PaperImportItem{{Question: q}}},
			false,
		),
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, struct {
		dto.Question
		Images map[string]string `json:"images,omitempty"`
	}{q, images})
}

func PreviewQuestion(c *gin.Context) error {
	var doc questioncontent.Document
	if err := params.ReadJSON(c, &doc); err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	data, err := renders.QuestionView(c.Request.Context(), doc)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}
