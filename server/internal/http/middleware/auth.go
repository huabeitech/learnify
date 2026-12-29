package middleware

import (
	"strings"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"

	"github.com/gin-gonic/gin"
)

const (
	currentUserKey    = "auth.currentUser"
	currentSessionKey = "auth.currentSession"
)

func AuthenticateOrg(c *gin.Context) {
	authenticateType(c, enums.UserTypeUser)
}

func AuthenticateAdmin(c *gin.Context) {
	authenticateType(c, enums.UserTypeAdmin)
}

func authenticateType(c *gin.Context, userType enums.UserType) {
	parts := strings.Fields(c.GetHeader("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		httpx.Abort(c, httpx.NewError(httpx.CodeUnauthorized, "未登录或登录已过期"))
		return
	}
	user, session, err := services.AuthService.CurrentUser(parts[1], userType)
	if err != nil {
		httpx.Abort(c, httpx.NewError(httpx.CodeUnauthorized, "未登录或登录已过期"))
		return
	}
	if session.Entry != string(userType) ||
		(userType == enums.UserTypeAdmin && user.UserType != enums.UserTypeAdmin) ||
		(userType == enums.UserTypeUser && user.OrganizationID == nil) {
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "账号类型无权访问此入口"))
		return
	}
	if user.MustChangePassword && c.FullPath() != "/api/v1/org/auth/me" &&
		c.FullPath() != "/api/v1/org/auth/logout" &&
		c.FullPath() != "/api/v1/org/auth/password" {
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "请先修改初始密码"))
		return
	}
	if userType == enums.UserTypeUser {
		// Existing attempts retain their original exam deadline, but new attempts are blocked.
		path := c.FullPath()
		allowed := path == "/api/v1/org/auth/me" || path == "/api/v1/org/auth/logout" ||
			path == "/api/v1/org/auth/password" ||
			path == "/api/v1/org/billing" || path == "/api/v1/org/billing/credits" ||
			strings.HasPrefix(path, "/api/v1/org/exams/:id/attempts/:attemptId/")
		if !allowed {
			seat := user.ID
			// 管理员仍能进入管理端调整超额名额，学员入口统一检查。
			if user.UserType == enums.UserTypeAdmin ||
				len(orgRoutePermissions[c.Request.Method+" "+path]) > 0 ||
				strings.HasPrefix(path, "/api/v1/org/auth/") {
				seat = ""
			}
			if e := entitlement.CheckAccess(sqls.DB().WithContext(c.Request.Context()), *user.OrganizationID, seat); e != nil {
				message := "服务未生效或已到期，请联系管理员"
				if ce, ok := e.(*httpx.CodeError); ok {
					message = ce.Message
				}
				httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, message))
				return
			}
		}
		ctx := tenant.WithOrganization(c.Request.Context(), *user.OrganizationID)
		c.Request = c.Request.WithContext(ctx)
	}
	c.Set(currentUserKey, user)
	c.Set(currentSessionKey, *session)
}

func RequireOrgAdmin(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok || !user.IsOrgAdmin {
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "没有管理员权限"))
	}
}

func CurrentUser(c *gin.Context) (dto.UserResponse, bool) {
	value, _ := c.Get(currentUserKey)
	user, ok := value.(dto.UserResponse)
	return user, ok
}

func CurrentSessionID(c *gin.Context) (uint64, bool) {
	value, _ := c.Get(currentSessionKey)
	session, ok := value.(model.LoginSession)
	return session.ID, ok
}
