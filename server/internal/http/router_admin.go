package http

import (
	"learnify/server/internal/http/handler/admin"
	"learnify/server/internal/http/handler/auth"
	"learnify/server/internal/http/middleware"

	"github.com/gin-gonic/gin"
)

// registerPlatformRoutes 注册 /admin 下的平台运营接口，使用独立的平台管理员会话。
func registerPlatformRoutes(platform *gin.RouterGroup) {
	platform.POST("/auth/login", handle(auth.AdminLogin))
	// 除登录外，平台接口都要求管理员已登录并完成初始密码修改。
	adminAPI := platform.Group("", middleware.AuthenticateAdmin, middleware.RequirePasswordChanged)

	adminAPI.GET("/overview", handle(admin.Overview))
	adminAPI.GET("/logs", handle(admin.Logs))
	adminAPI.GET("/users", handle(admin.ListUsers))
	adminAPI.GET("/organization-options", handle(admin.OrganizationOptions))
	registerPlatformOrganizations(adminAPI.Group("/organizations"))

	// 当前管理员维护自己的会话、密码、头像和资料。
	account := adminAPI.Group("/auth")
	account.GET("/me", handle(auth.Me))
	account.POST("/logout", handle(auth.AdminLogout))
	account.PUT("/password", handle(auth.AdminChangePassword))
	account.PUT("/profile", handle(admin.Profile))
	account.PUT("/avatar", handle(auth.UpdateAvatar))
	account.GET("/avatar/:id", handle(auth.Avatar))

	// 管理平台管理员账号，包括新增、编辑、重置密码和启停。
	administrators := adminAPI.Group("/administrators")
	administrators.POST("", handle(admin.CreateAdministrator))
	administrators.PUT("/:userID", handle(admin.EditAdministrator))
	administrators.POST("/:userID/reset-password", handle(admin.ResetAdministratorPassword))
	administrators.PATCH("/:userID/status", handle(admin.AdministratorStatus))

	// 查询邮件发送记录、查看详情和重发邮件。
	mail := adminAPI.Group("/mail-records")
	mail.GET("", handle(admin.MailRecords))
	mail.GET("/:recordID", handle(admin.MailRecord))
	mail.POST("/:recordID/resend", handle(admin.ResendMail))

	// 维护服务套餐和模型费率，查询模型用量统计。
	adminAPI.GET("/plans", handle(admin.Plans))
	adminAPI.POST("/plans", handle(admin.Plans))
	adminAPI.GET("/model-rates", handle(admin.Rates))
	adminAPI.POST("/model-rates", handle(admin.Rates))
	adminAPI.GET("/token-stats", handle(admin.TokenStats))
}

// registerPlatformOrganizations 管理组织信息、服务状态、账单及组织成员。
func registerPlatformOrganizations(orgs *gin.RouterGroup) {
	orgs.GET("", handle(admin.ListOrganizations))
	orgs.POST("", handle(admin.CreateOrganization))
	orgs.GET("/:id", handle(admin.Organization))
	orgs.PATCH("/:id", handle(admin.UpdateOrganization))
	orgs.PATCH("/:id/status", handle(admin.SetOrganizationStatus))

	// 查询组织积分明细，查看或执行对账。
	orgs.GET("/:id/credits", handle(admin.Entries))
	orgs.GET("/:id/reconcile", handle(admin.Reconcile))
	orgs.POST("/:id/reconcile", handle(admin.Reconcile))

	// 查看和调整组织账单，处理组织提交的咨询。
	billing := orgs.Group("/:id/billing")
	billing.GET("", handle(admin.Billing))
	billing.POST("", handle(admin.Billing))
	billing.POST("/resolve", middleware.BodyLimit(4096), handle(admin.ResolveRequest))

	// 平台管理员可在指定组织内查询、编辑成员，重置密码和调整账号状态。
	members := orgs.Group("/:id/users")
	members.GET("", handle(admin.Users))
	members.GET("/:userID", handle(admin.Member))
	members.PUT("/:userID", handle(admin.EditMember))
	members.POST("/:userID/reset-password", handle(admin.ResetPassword))
	members.PATCH("/:userID/status", handle(admin.Status))

	// 处理成员激活，包括重发通知、修改邮箱和设置密码。
	activation := members.Group("/:userID/activation")
	activation.POST("/resend", handle(admin.ChangeActivation("resend")))
	activation.PUT("/email", handle(admin.ChangeActivation("email")))
	activation.POST("/password", handle(admin.ChangeActivation("password")))
}
