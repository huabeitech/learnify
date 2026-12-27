package training

import (
	tr "learnify/server/internal/services/training"
	"net/http"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
)

func Practices(learner bool) func(*gin.Context) error {
	return func(c *gin.Context) error {
		query := params.NewQueryParams(c)
		page, err := query.Page()
		if err != nil {
			return err
		}
		service := trainingScope(c)
		var practices dto.PageResult[dto.PracticeSummary]
		if learner {
			group, groupErr := readLearnerTaskGroup(query)
			if groupErr != nil {
				return groupErr
			}
			practices, err = tr.TrainingService.LearnerPractices(service, page, group)
		} else {
			practices, err = tr.TrainingService.PracticeList(service, page, false)
		}
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, practices)
	}
}

func PracticeRecords(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	var status dto.PracticeRecordStatus
	err = query.ReadFilters(
		params.Filter("status", &status, func(raw string) (dto.PracticeRecordStatus, error) {
			value := dto.PracticeRecordStatus(raw)
			switch value {
			case dto.PracticeRecordActive, dto.PracticeRecordCompleted, dto.PracticeRecordStopped:
				return value, nil
			default:
				return "", httpx.NewError(httpx.CodeInvalidParam, "练习记录状态无效")
			}
		}).IgnoringEmpty(),
	)
	if err != nil {
		return err
	}
	records, err := tr.TrainingService.PracticeRecords(
		trainingScope(c),
		page,
		c.Query("keyword"),
		status,
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, records)
}

func Practice(learner bool) func(*gin.Context) error {
	return func(c *gin.Context) error {
		practiceID, _ := httpx.GetPathUint64(c, "id")
		detail, err := tr.TrainingService.PracticeDetail(trainingScope(c), practiceID, learner)
		if err != nil {
			return err
		}
		c.Header("Cache-Control", "no-store")
		data, err := renders.QuestionView(c.Request.Context(), detail)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, data)
	}
}

func SavePractice(c *gin.Context) error {
	status := http.StatusCreated
	var practiceID uint64
	if c.Param("id") != "" {
		practiceID, _ = httpx.GetPathUint64(c, "id")
		if practiceID == 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "练习 ID 无效")
		}
		status = http.StatusOK
	}
	var in dto.PracticeInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	savedID, err := tr.TrainingService.SavePractice(trainingScope(c), practiceID, in)
	if err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, status, savedID)
}

func InvitePractice(c *gin.Context) error {
	var in dto.Audience
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	practiceID, _ := httpx.GetPathUint64(c, "id")
	if err := tr.TrainingService.InvitePractice(trainingScope(c), practiceID, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func PracticePeople(c *gin.Context) error {
	page, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	people, err := tr.TrainingService.PracticePeople(trainingScope(c), page, c.Query("keyword"))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, people)
}

func PracticeRoster(c *gin.Context) error {
	page, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	practiceID, _ := httpx.GetPathUint64(c, "id")
	roster, err := tr.TrainingService.PracticeRoster(trainingScope(c), practiceID, page)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, roster)
}

func StudyPractice(c *gin.Context) error {
	c.Writer.Header().Set("Cache-Control", "no-store")
	practiceID, _ := httpx.GetPathUint64(c, "id")
	detail, err := tr.TrainingService.StudyPractice(trainingScope(c), practiceID)
	if err != nil {
		return err
	}
	data, err := renders.QuestionView(c.Request.Context(), detail)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func StartPractice(c *gin.Context) error {
	practiceID, _ := httpx.GetPathUint64(c, "id")
	if err := tr.TrainingService.StartPractice(trainingScope(c), practiceID); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func SubmitPractice(c *gin.Context) error {
	var in dto.PracticeSubmission
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	practiceID, _ := httpx.GetPathUint64(c, "id")
	if err := tr.TrainingService.SubmitPractice(trainingScope(c), practiceID, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func RestartPractice(c *gin.Context) error {
	var in dto.PracticeRoundRequest
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	practiceID, _ := httpx.GetPathUint64(c, "id")
	if err := tr.TrainingService.RestartPractice(trainingScope(c), practiceID, in.Round); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
