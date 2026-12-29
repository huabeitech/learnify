package http

import (
	"io"
	"net/http"

	"learnify/server/internal/http/handler/admin"
	"learnify/server/internal/http/handler/agent"
	"learnify/server/internal/http/handler/auth"
	"learnify/server/internal/http/handler/system"
	"learnify/server/internal/http/handler/training"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/scorm"

	"github.com/gin-gonic/gin"
)

// NewRouter 配置全局中间件和错误处理，挂载 Agent、公共接口、平台运营端和组织端路由。
func NewRouter() http.Handler {
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.HandleMethodNotAllowed = true
	router.UseRawPath = true
	router.UnescapePathValues = false

	router.Use(
		middleware.RequestID,
		middleware.Gzip(),
		gin.CustomRecoveryWithWriter(io.Discard, recoverPanic),
	)
	router.NoRoute(func(c *gin.Context) {
		writeError(c, httpx.NewError(httpx.CodeNotFound, "接口不存在"))
	})
	router.NoMethod(methodNotAllowed)

	// Agent 使用独立的内部接口和认证方式。
	agent.Routes(router)
	api := router.Group("/api/v1")

	registerPublicRoutes(api)
	registerPlatformRoutes(api.Group("/admin"))
	registerOrganizationRoutes(api.Group("/org"))
	return scorm.WithPlayer(router)
}

// registerPublicRoutes 注册无需登录的健康检查、账号激活和试题展示资源接口。
func registerPublicRoutes(api *gin.RouterGroup) {
	api.GET("/system/health", handle(system.Health))
	api.POST("/public/activation/verify", middleware.BodyLimit(4096), handle(admin.Activate(false)))
	api.POST("/public/activation/confirm", middleware.BodyLimit(4096), handle(admin.Activate(true)))

	assets := api.Group("/assets")
	assets.GET("/question-view.css", handle(training.QuestionStyles))
	assets.GET("/katex/fonts/:name", handle(training.QuestionMathFont))
}

// registerOrganizationRoutes 注册 /org 下学员端和管理端共用的账号接口，并按访问条件分组。
func registerOrganizationRoutes(org *gin.RouterGroup) {
	registerLoginRoutes(org.Group("/auth"))
	org.GET("/public-certificates/:token", handle(training.VerifyCertificate))

	// 首次登录尚未修改密码时，也要能查询当前账号、退出和修改密码。
	signedIn := org.Group("", middleware.AuthenticateOrg)
	session := signedIn.Group("/auth")
	session.GET("/me", handle(auth.Me))
	session.POST("/logout", handle(auth.Logout))
	session.PUT("/password", handle(auth.ChangePassword))

	// 通过初始密码检查后，学员端单独判断学习资格，个人资料和管理端要求组织服务有效。
	verified := signedIn.Group("", middleware.RequirePasswordChanged)
	active := verified.Group("", middleware.RequireActiveService)
	profile := active.Group("/auth")
	profile.PUT("/avatar", handle(auth.UpdateAvatar))
	profile.GET("/avatar/:id", handle(auth.Avatar))
	profile.PUT("/profile", handle(auth.UpdateProfile))
	profile.GET("/username-available", handle(auth.UsernameAvailable))

	registerOrganizationAdminRoutes(verified, active)
	registerLearnerRoutes(verified)
	registerManagementRoutes(active)
}

// registerLoginRoutes 处理组织账号的密码登录、自助注册和第三方登录。
func registerLoginRoutes(orgAuth *gin.RouterGroup) {
	orgAuth.POST("/login", handle(auth.Login))

	// 注册流程包括查询注册选项、发送和校验验证码、创建账号。
	registration := orgAuth.Group("/registration", middleware.BodyLimit(4096))
	registration.GET("", handle(auth.RegistrationOptions))
	registration.POST("/code", handle(auth.SendRegistrationCode))
	registration.POST("/verify", handle(auth.VerifyRegistration))
	registration.POST("", handle(auth.Register))

	// 第三方登录包括查询可用方式、发起授权、接收回调和换取登录凭证。
	external := orgAuth.Group("/external")
	external.GET("/options", handle(auth.ExternalLoginOptions))
	external.POST("/start", middleware.BodyLimit(8<<10), handle(auth.StartExternalLogin))
	external.GET("/callback", handle(auth.ExternalLoginCallback))
	external.POST("/exchange", middleware.BodyLimit(8<<10), handle(auth.ExchangeExternalLogin))
}

// registerOrganizationAdminRoutes 注册仅限组织管理员使用的登录配置、账号绑定和账单接口。
func registerOrganizationAdminRoutes(verified, active *gin.RouterGroup) {
	admins := active.Group("", middleware.RequireOrgAdmin)
	settings := admins.Group("/login-providers")
	settings.GET("", handle(auth.ExternalLoginSettings))
	settings.PUT("/:provider", middleware.BodyLimit(16<<10), handle(auth.SaveExternalLoginProvider))

	// 管理员可以查看和解除指定成员的第三方账号绑定。
	bindings := admins.Group("/users/:id/external-identities")
	bindings.GET("", handle(auth.UserExternalIdentities))
	bindings.DELETE("/:provider", handle(auth.UnbindUserExternalIdentity))

	// 服务过期后仍允许管理员查看账单和积分，提交咨询需要服务有效。
	billing := verified.Group("/billing", middleware.RequireOrgAdmin)
	billing.GET("", handle(admin.Mine))
	billing.GET("/credits", handle(admin.Entries))
	admins.POST("/billing/requests", middleware.BodyLimit(8192), handle(admin.Inquire))
}
