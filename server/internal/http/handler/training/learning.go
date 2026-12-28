package training

import (
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"
	"strings"

	"github.com/gin-gonic/gin"
)

func LearningCategories(c *gin.Context) error {
	items, err := services.LearningService.Categories(trainingScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, items)
}

func LearningList(c *gin.Context) error {
	query := params.NewQueryParams(c)
	var categoryID uint64
	if err := query.ReadFilters(params.Filter("categoryId", &categoryID, params.PositiveUint64("课程分类无效"))); err != nil {
		return err
	}
	page, err := query.Page()
	if err != nil {
		return err
	}
	result, err := services.LearningService.List(
		trainingScope(c),
		c.Query("group"),
		strings.TrimSpace(c.Query("keyword")),
		categoryID,
		page,
		c.Query("state"),
		c.Query("kind"),
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func LearningDetail(scope string) func(c *gin.Context) error {
	return func(c *gin.Context) error {
		id, _ := httpx.GetPathUint64(c, "id")
		result, err := services.LearningService.Detail(trainingScope(c), scope, id)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, result)
	}
}

func RecordCourseView(scope string) func(c *gin.Context) error {
	return func(c *gin.Context) error {
		id, err := httpx.GetPathUint64(c, "id")
		if err != nil || id == 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "课程参数无效")
		}
		count, err := services.LearningService.RecordCourseView(trainingScope(c), scope, id)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, count)
	}
}

func LearningCover(scope string) func(c *gin.Context) error {
	return func(c *gin.Context) error {
		id, _ := httpx.GetPathUint64(c, "id")
		file, err := services.LearningService.Cover(trainingScope(c), scope, id)
		if err != nil {
			return err
		}
		defer file.Close()
		c.Header("Cache-Control", "private, no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		return httpx.Stream(c, 200, "image/jpeg", file)
	}
}

func chapterIDs(c *gin.Context) (uint64, uint64, error) {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil || id == 0 {
		return 0, 0, httpx.NewError(httpx.CodeInvalidParam, "报名记录参数无效")
	}
	chapter, err := httpx.GetPathUint64(c, "chapter")
	if err != nil || chapter == 0 {
		return 0, 0, httpx.NewError(httpx.CodeInvalidParam, "章节参数无效")
	}
	return id, chapter, nil
}

func LearningPDF(c *gin.Context) error {
	id, chapter, err := chapterIDs(c)
	if err != nil {
		return err
	}
	file, err := services.LearningService.PDF(trainingScope(c), id, chapter)
	if err != nil {
		return err
	}
	return streamCourseFile(c, file)
}

func JoinCourse(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	result, err := services.LearningService.JoinCourse(trainingScope(c), id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func HomeSchedule(c *gin.Context) error {
	data, err := services.LearningService.HomeSchedule(trainingScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func HomeCourses(c *gin.Context) error {
	data, err := services.LearningService.HomeCourses(trainingScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func OpenChapter(c *gin.Context) error {
	id, chapter, err := chapterIDs(c)
	if err != nil {
		return err
	}
	if err := services.LearningService.OpenChapter(trainingScope(c), id, chapter); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SaveReadingPosition(c *gin.Context) error {
	id, chapter, err := chapterIDs(c)
	if err != nil {
		return err
	}
	var in dto.ReadingPosition
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := services.LearningService.SaveReadingPosition(trainingScope(c), id, chapter, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func StudyChapter(c *gin.Context) error {
	id, ch, err := chapterIDs(c)
	if err != nil {
		return err
	}
	var in dto.StudyInput
	if err = params.ReadJSON(c, &in); err != nil {
		return err
	}
	result, err := services.LearningService.StudyChapter(trainingScope(c), id, ch, in)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
func EnrollmentDetail(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	result, err := services.LearningService.EnrollmentDetail(trainingScope(c), id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func LearningOverview(c *gin.Context) error {
	data, err := services.LearningService.Overview(trainingScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}
