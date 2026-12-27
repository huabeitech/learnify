package training

import (
	tr "learnify/server/internal/services/training"
	"net/http"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"

	"github.com/gin-gonic/gin"
)

func PaperCategories(c *gin.Context) error {
	result, err := tr.TrainingService.PaperCategories(trainingScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func CreatePaperCategory(c *gin.Context) error {
	return savePaperCategory(c, 0, http.StatusCreated)
}

func UpdatePaperCategory(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	if id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "分类 ID 无效")
	}
	return savePaperCategory(c, id, http.StatusOK)
}

func savePaperCategory(c *gin.Context, id uint64, status int) error {
	var input struct {
		Name string `json:"name"`
	}
	if err := params.ReadJSON(c, &input); err != nil {
		return err
	}
	if err := tr.TrainingService.SavePaperCategory(trainingScope(c), id, input.Name); err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, status, nil)
}

func DeletePaperCategory(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	if id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "分类 ID 无效")
	}
	if err := tr.TrainingService.DeletePaperCategory(trainingScope(c), id); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SetPaperCategory(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	if id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "试卷 ID 无效")
	}
	var input struct {
		CategoryID *uint64 `json:"categoryId"`
	}
	if err := params.ReadJSON(c, &input); err != nil {
		return err
	}
	if input.CategoryID == nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请选择试卷分类")
	}
	if err := tr.TrainingService.SetPaperCategory(trainingScope(c), id, *input.CategoryID); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SetPaperCategories(c *gin.Context) error {
	var input struct {
		PaperIDs   []uint64 `json:"paperIds"`
		CategoryID *uint64  `json:"categoryId"`
	}
	if err := params.ReadJSON(c, &input); err != nil {
		return err
	}
	if input.CategoryID == nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请选择试卷分类")
	}
	if err := tr.TrainingService.SetPaperCategories(trainingScope(c), input.PaperIDs, *input.CategoryID); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
