package training

import (
	tr "learnify/server/internal/services/training"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
)

func examAttemptIDs(c *gin.Context) (string, string, error) {
	c.Header("Cache-Control", "no-store")
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return "", "", err
	}
	attempt, err := httpx.GetPathUUID(c, "attemptId")
	return id, attempt, err
}

func SyncExamWindow(c *gin.Context) error {
	id, attempt, err := examAttemptIDs(c)
	if err != nil {
		return err
	}
	var in dto.ExamWindowRequest
	if err = params.ReadJSON(c, &in); err != nil {
		return err
	}
	out, err := tr.TrainingService.SyncExamWindow(trainingScope(c), id, attempt, in)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}

func ExamIntegrity(c *gin.Context) error {
	id, attempt, err := examAttemptIDs(c)
	if err != nil {
		return err
	}
	out, err := tr.TrainingService.ExamIntegrity(trainingScope(c), id, attempt)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}

func DecideExamIntegrity(c *gin.Context) error {
	id, attempt, err := examAttemptIDs(c)
	if err != nil {
		return err
	}
	in := dto.IntegrityDecision{Revision: -1}
	if err = params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err = tr.TrainingService.DecideExamIntegrity(trainingScope(c), id, attempt, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
