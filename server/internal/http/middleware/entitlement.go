package middleware

import (
	"learnify/server/internal/entitlement"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"

	"github.com/gin-gonic/gin"
)

func RequireActiveService(c *gin.Context) {
	checkAccess(c, false)
}

func RequireLearnerAccess(c *gin.Context) {
	checkAccess(c, true)
}

func checkAccess(c *gin.Context, checkSeat bool) {
	user, ok := CurrentUser(c)
	if !ok || user.OrganizationID == nil {
		abortUnauthorized(c)
		return
	}
	// 平台管理员不占学员名额，组织管理员按普通成员处理。
	var learnerID string
	if checkSeat && user.UserType != enums.UserTypeAdmin {
		learnerID = user.ID
	}
	db := sqls.DB().WithContext(c.Request.Context())
	if err := entitlement.CheckAccess(db, *user.OrganizationID, learnerID); err != nil {
		message := "服务未生效或已到期，请联系管理员"
		if ce, ok := err.(*httpx.CodeError); ok {
			message = ce.Message
		}
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, message))
	}
}
