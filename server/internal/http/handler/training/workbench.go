package training

import (
	tr "learnify/server/internal/services/training"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/httpx"
)

func Workbench(c *gin.Context) error {
	user, _ := middleware.CurrentUser(c)
	result, err := tr.TrainingService.Workbench(trainingScope(c), func(code string) bool {
		return constant.HasPermission(user.IsOrgAdmin, user.Permissions, code)
	})
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
