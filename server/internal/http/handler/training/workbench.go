package training

import (
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func Workbench(c *gin.Context) error {
	user, _ := middleware.CurrentUser(c)
	result, err := services.Workbench(trainingScope(c), user.HasPermission)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
