package middleware

import (
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

// RequireAnyPermission requires at least one declared permission, including its dependencies.
func RequireAnyPermission(
	first constant.PermissionDefinition,
	alternatives ...constant.PermissionDefinition,
) gin.HandlerFunc {
	permissions := append([]constant.PermissionDefinition{first}, alternatives...)
	return func(c *gin.Context) {
		user, ok := CurrentUser(c)
		if !ok || !user.HasAnyPermission(permissions...) {
			httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "没有操作权限"))
		}
	}
}

func RequireOrgAdmin(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok || !user.IsOrgAdmin {
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "没有管理员权限"))
	}
}
