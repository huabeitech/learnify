package training

import (
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"strings"

	"github.com/gin-gonic/gin"
)

func LearningCategories(c *gin.Context) error {
	items, err := newTrainingService(c).LearningCategories()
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
	result, err := newTrainingService(
		c,
	).LearningList(c.Query("group"), strings.TrimSpace(c.Query("keyword")), categoryID, page, c.Query("state"), c.Query("kind"))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func LearningDetail(scope string) func(c *gin.Context) error {
	return func(c *gin.Context) error {
		id, _ := httpx.GetPathUint64(c, "id")
		result, err := newTrainingService(c).LearningDetail(scope, id)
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
		count, err := newTrainingService(c).RecordCourseView(scope, id)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, count)
	}
}

func LearningCover(scope string) func(c *gin.Context) error {
	return func(c *gin.Context) error {
		id, _ := httpx.GetPathUint64(c, "id")
		file, err := newTrainingService(c).LearningCover(scope, id)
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
	file, err := newTrainingService(c).LearningPDF(id, chapter)
	if err != nil {
		return err
	}
	return streamCourseFile(c, file)
}

func JoinCourse(c *gin.Context) error {
	id, _ := httpx.GetPathUint64(c, "id")
	result, err := newTrainingService(c).JoinCourse(id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func HomeSchedule(c *gin.Context) error {
	data, err := newTrainingService(c).HomeSchedule()
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func HomeCourses(c *gin.Context) error {
	data, err := newTrainingService(c).HomeCourses()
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
	if err := newTrainingService(c).OpenChapter(id, chapter); err != nil {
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
	if err := newTrainingService(c).SaveReadingPosition(id, chapter, in); err != nil {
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
	result, err := newTrainingService(c).StudyChapter(id, ch, in)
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
	result, err := newTrainingService(c).EnrollmentDetail(id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func LearningOverview(c *gin.Context) error {
	data, err := newTrainingService(c).LearningOverview()
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}
