package training

import (
	"github.com/gin-gonic/gin"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
)

func ExamRecords(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	status := c.Query("status")
	switch status {
	case "", "in_progress", "manual", "timeout":
	default:
		return httpx.NewError(httpx.CodeInvalidParam, "考试记录状态无效")
	}
	c.Header("Cache-Control", "no-store")
	result, err := newTrainingService(c).ExamRecords(page, c.Query("keyword"), status)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func LearnerExams(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	group, err := readLearnerTaskGroup(query)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	rows, err := newTrainingService(c).LearnerExamList(page, group)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, rows)
}

func LearnerExam(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	result, err := newTrainingService(c).LearnerExam(id)
	if err != nil {
		return err
	}
	data, err := renders.QuestionView(c.Request.Context(), result)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func LearnerExamResults(blanksOnly bool) func(*gin.Context) error {
	return func(c *gin.Context) error {
		id, err := httpx.GetPathUUID(c, "id")
		if err != nil {
			return err
		}
		attemptID, err := httpx.GetPathUUID(c, "attemptId")
		if err != nil {
			return err
		}
		c.Header("Cache-Control", "no-store")
		svc := newTrainingService(c)
		var result any
		if blanksOnly {
			result, err = svc.LearnerBlankResults(id, attemptID)
		} else {
			result, err = svc.LearnerExamResults(id, attemptID)
		}
		if err != nil {
			return err
		}
		data, err := renders.QuestionView(c.Request.Context(), result)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, data)
	}
}

func StartLearnerExam(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	var in dto.LearnerExamStart
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := newTrainingService(c).StartLearnerExam(id, in.AttemptNo); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SaveLearnerExamCurrentQuestion(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	attemptID, err := httpx.GetPathUUID(c, "attemptId")
	if err != nil {
		return err
	}
	var in dto.LearnerExamCurrentQuestion
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := newTrainingService(c).SaveLearnerExamCurrentQuestion(id, attemptID, in.CurrentPaperItemID); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SaveLearnerExamAnswer(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	attemptID, err := httpx.GetPathUUID(c, "attemptId")
	if err != nil {
		return err
	}
	itemID, err := httpx.GetPathUint64(c, "itemId")
	if err != nil || itemID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "卷面题目 ID 无效")
	}
	in := dto.LearnerExamAnswer{Revision: -1, Answer: &dto.Answer{}}
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	result, err := newTrainingService(c).SaveLearnerExamAnswer(id, attemptID, itemID, in)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func SubmitLearnerExam(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	attemptID, err := httpx.GetPathUUID(c, "attemptId")
	if err != nil {
		return err
	}
	if err := newTrainingService(c).SubmitLearnerExam(id, attemptID); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
