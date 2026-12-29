package middleware

import (
	"learnify/server/internal/entitlement"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/tenant"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RequireActiveService(c *gin.Context) {
	checkAccess(c, func(db *gorm.DB, id uint64) error {
		return entitlement.Check(db, id, "")
	})
}

func RequireLearnerAccess(c *gin.Context) {
	checkAccess(c, entitlement.CheckLearning)
}

func checkAccess(c *gin.Context, check func(*gorm.DB, uint64) error) {
	ctx := c.Request.Context()
	id := tenant.OrganizationID(ctx)
	if id == 0 {
		abortUnauthorized(c)
		return
	}
	if err := check(sqls.DB().WithContext(ctx), id); err != nil {
		message := "服务未生效或已到期，请联系管理员"
		if ce, ok := err.(*httpx.CodeError); ok {
			message = ce.Message
		}
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, message))
	}
}
