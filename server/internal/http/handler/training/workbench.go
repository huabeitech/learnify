package training

import (
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/httpx"
)

func Workbench(c *gin.Context) error {
	user, _ := middleware.CurrentUser(c)
	result, err := services.Workbench(trainingScope(c), func(code string) bool {
		return constant.HasPermission(user.IsOrgAdmin, user.Permissions, code)
	})
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
