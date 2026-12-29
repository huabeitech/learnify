package middleware

import (
	"errors"
	"strings"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"

	"github.com/gin-gonic/gin"
)

const (
	currentUserKey      = "auth.currentUser"
	currentSessionIDKey = "auth.currentSessionID"
)

func AuthenticateOrg(c *gin.Context) {
	authenticate(c, enums.UserTypeUser)
}

func AuthenticateAdmin(c *gin.Context) {
	authenticate(c, enums.UserTypeAdmin)
}

func authenticate(c *gin.Context, entry enums.UserType) {
	parts := strings.Fields(c.GetHeader("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		abortUnauthorized(c)
		return
	}
	user, session, err := services.AuthService.CurrentUser(parts[1], entry)
	if errors.Is(err, services.ErrEntryForbidden) {
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "账号类型无权访问此入口"))
		return
	}
	if err != nil {
		abortUnauthorized(c)
		return
	}
	if entry == enums.UserTypeUser {
		ctx := tenant.WithOrganization(c.Request.Context(), *user.OrganizationID)
		c.Request = c.Request.WithContext(ctx)
	}
	c.Set(currentUserKey, user)
	c.Set(currentSessionIDKey, session.ID)
}

func abortUnauthorized(c *gin.Context) {
	httpx.Abort(c, httpx.NewError(httpx.CodeUnauthorized, "未登录或登录已过期"))
}

func RequirePasswordChanged(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok {
		abortUnauthorized(c)
		return
	}
	if user.MustChangePassword {
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "请先修改初始密码"))
	}
}

func CurrentUser(c *gin.Context) (dto.UserResponse, bool) {
	value, _ := c.Get(currentUserKey)
	user, ok := value.(dto.UserResponse)
	return user, ok
}

func CurrentSessionID(c *gin.Context) (uint64, bool) {
	value, _ := c.Get(currentSessionIDKey)
	id, ok := value.(uint64)
	return id, ok
}
