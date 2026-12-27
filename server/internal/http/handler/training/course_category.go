package training

import (
	tr "learnify/server/internal/services/training"
	"net/http"
	"time"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"

	"github.com/gin-gonic/gin"
)

func CourseCategories(c *gin.Context) error {
	result, err := tr.TrainingService.CourseCategories(trainingScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func CreateCourseCategory(c *gin.Context) error {
	return saveCourseCategory(c, 0, http.StatusCreated)
}

func UpdateCourseCategory(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	if id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程分类 ID 无效")
	}
	return saveCourseCategory(c, id, http.StatusOK)
}

func saveCourseCategory(c *gin.Context, id uint64, status int) error {
	var input struct {
		Name string `json:"name"`
	}
	if err := params.ReadJSON(c, &input); err != nil {
		return err
	}
	if err := tr.TrainingService.SaveCourseCategory(trainingScope(c), id, input.Name); err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, status, nil)
}

func DeleteCourseCategory(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	if id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程分类 ID 无效")
	}
	if err := tr.TrainingService.DeleteCourseCategory(trainingScope(c), id); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func MoveCourseCategory(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	if id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程分类 ID 无效")
	}
	var input dto.TreeMove
	if err := params.ReadJSON(c, &input); err != nil {
		return err
	}
	if err := tr.TrainingService.MoveCourseCategory(trainingScope(c), id, input); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SetCourseCategory(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	if id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "课程 ID 无效")
	}
	var input struct {
		CategoryID    *uint64   `json:"categoryId"`
		BaseUpdatedAt time.Time `json:"baseUpdatedAt"`
	}
	if err := params.ReadJSON(c, &input); err != nil {
		return err
	}
	if input.CategoryID == nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请选择课程分类")
	}
	updated, err := tr.TrainingService.SetCourseCategory(
		trainingScope(c),
		id,
		*input.CategoryID,
		input.BaseUpdatedAt,
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, updated)
}
