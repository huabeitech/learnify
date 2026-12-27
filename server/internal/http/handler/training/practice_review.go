package training

import (
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
	tr "learnify/server/internal/services/training"

	"github.com/gin-gonic/gin"
)

func Reviews(session bool) func(*gin.Context) error {
	return func(c *gin.Context) error {
		q := params.NewQueryParams(c)
		page, err := q.Page()
		if err != nil {
			return err
		}
		f := dto.ReviewFilter{
			PageQuery:  page,
			Collection: c.DefaultQuery("collection", "pending"),
			Keyword:    c.Query("keyword"),
		}
		switch f.Collection {
		case "pending", "mastered", "all", "favorites":
		default:
			return httpx.NewError(httpx.CodeInvalidParam, "复习范围无效")
		}
		err = q.ReadFilters(
			params.Filter("item", &f.ItemID, params.PositiveUint64("题目 ID 无效")),
			params.Filter("practiceId", &f.PracticeID, params.PositiveUint64("练习 ID 无效")).
				IgnoringEmpty(),
		)
		if err != nil {
			return err
		}
		list, err := tr.TrainingService.Reviews(trainingScope(c), f, session)
		if err != nil {
			return err
		}
		return writeReview(c, list)
	}
}

func writeReview(c *gin.Context, v any) error {
	c.Header("Cache-Control", "no-store")
	data, err := renders.QuestionView(c.Request.Context(), v)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func ReviewDetail(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "item")
	if err != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "题目 ID 无效")
	}
	detail, err := tr.TrainingService.ReviewDetail(trainingScope(c), id)
	if err != nil {
		return err
	}
	return writeReview(c, detail)
}

func UpdateReview(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "item")
	if err != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "题目 ID 无效")
	}
	if err = tr.TrainingService.UpdateReview(trainingScope(c), id, c.Param("action")); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SubmitReview(c *gin.Context) error {
	var in dto.ReviewSubmission
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	id, err := httpx.ParseUUID(in.SubmissionID)
	if err != nil {
		return err
	}
	in.SubmissionID = id
	correct, err := tr.TrainingService.SubmitReview(trainingScope(c), in)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, correct)
}
