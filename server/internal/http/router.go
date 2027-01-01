package http

import (
	"io"
	"net/http"

	"learnify/server/internal/http/handler/admin"
	"learnify/server/internal/http/handler/agent"
	"learnify/server/internal/http/handler/auth"
	"learnify/server/internal/http/handler/system"
	"learnify/server/internal/http/handler/training"
	"learnify/server/internal/http/internal/routing"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/scorm"

	"github.com/gin-gonic/gin"
)

// Router 供各业务模块按路径和权限注册子路由。
type Router = routing.Router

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
	routing.New(router).Route("/api/v1", func(r *Router) {
		registerPublicRoutes(r)
		r.Route("/admin", registerPlatformRoutes)
		r.Route("/org", registerOrganizationRoutes)
	})
	return scorm.WithPlayer(router)
}

// registerPublicRoutes 注册无需登录的健康检查、账号激活和试题展示资源接口。
func registerPublicRoutes(api *Router) {
	api.GET("/system/health", handle(system.Health))
	api.Route("/public/activation", func(r *Router) {
		r.Use(middleware.BodyLimit(4096))
		r.POST("/verify", handle(admin.Activate(false)))
		r.POST("/confirm", handle(admin.Activate(true)))
	})

	api.Route("/assets", func(r *Router) {
		r.GET("/question-view.css", handle(training.QuestionStyles))
		r.GET("/katex/fonts/:name", handle(training.QuestionMathFont))
	})
}

// registerOrganizationRoutes 注册 /org 下学员端和管理端共用的账号接口，并按访问条件分组。
func registerOrganizationRoutes(org *Router) {
	org.Route("/auth", registerLoginRoutes)
	org.Route("/auth/password-reset", func(r *Router) {
		r.Use(middleware.BodyLimit(4096))
		r.POST("/request", handle(auth.RequestPasswordReset))
		r.POST("/verify", handle(auth.VerifyPasswordReset))
		r.POST("/confirm", handle(auth.ConfirmPasswordReset))
	})
	org.GET("/public-certificates/:token", handle(training.VerifyCertificate))

	// 首次登录尚未修改密码时，也要能查询当前账号、退出和修改密码。
	signedIn := org.With(middleware.AuthenticateOrg)
	signedIn.Route("/auth", func(r *Router) {
		r.GET("/me", handle(auth.Me))
		r.POST("/logout", handle(auth.Logout))
		r.PUT("/password", handle(auth.ChangePassword))
	})

	// 通过初始密码检查后，学员端单独判断学习资格，个人资料和管理端要求组织服务有效。
	verified := signedIn.With(middleware.RequirePasswordChanged)
	active := verified.With(middleware.RequireActiveService)
	active.Route("/auth", func(r *Router) {
		r.PUT("/avatar", handle(auth.UpdateAvatar))
		r.GET("/avatar/:id", handle(auth.Avatar))
		r.PUT("/profile", handle(auth.UpdateProfile))
		r.PUT("/username", handle(auth.ChangeUsername))
		r.POST("/email/code", handle(auth.SendEmailChangeCode))
		r.PUT("/email", handle(auth.ChangeEmail))
		r.GET("/username-available", handle(auth.UsernameAvailable))
	})

	registerOrganizationAdminRoutes(verified, active)
	registerLearnerRoutes(verified)
	registerManagementRoutes(active)
}

// registerLoginRoutes 处理组织账号的密码登录、自助注册和第三方登录。
func registerLoginRoutes(orgAuth *Router) {
	orgAuth.POST("/login", handle(auth.Login))

	// 学员凭邀请加入已有组织，与云端注册新组织分开。
	orgAuth.Route("/join", func(r *Router) {
		r.Use(middleware.BodyLimit(4096))
		r.GET("/:token", handle(auth.PreviewInvitation))
		r.POST("/code", handle(auth.SendInvitationCode))
		r.POST("/verify", handle(auth.VerifyInvitation))
		r.POST("", handle(auth.JoinOrganization))
	})

	// 注册流程包括查询注册选项、发送和校验验证码、创建账号。
	orgAuth.Route("/registration", func(r *Router) {
		r.Use(middleware.BodyLimit(4096))
		r.GET("", handle(auth.RegistrationOptions))
		r.POST("/code", handle(auth.SendRegistrationCode))
		r.POST("/verify", handle(auth.VerifyRegistration))
		r.POST("", handle(auth.Register))
	})

	// 第三方登录包括查询可用方式、发起授权、接收回调和换取登录凭证。
	orgAuth.Route("/external", func(r *Router) {
		r.GET("/options", handle(auth.ExternalLoginOptions))
		r.POST("/start", middleware.BodyLimit(8<<10), handle(auth.StartExternalLogin))
		r.GET("/callback", handle(auth.ExternalLoginCallback))
		r.POST("/exchange", middleware.BodyLimit(8<<10), handle(auth.ExchangeExternalLogin))
	})
}

// registerOrganizationAdminRoutes 注册仅限组织管理员使用的登录配置、账号绑定和账单接口。
func registerOrganizationAdminRoutes(verified, active *Router) {
	admins := active.With(middleware.RequireOrgAdmin)
	admins.Route("/login-providers", func(r *Router) {
		r.GET("", handle(auth.ExternalLoginSettings))
		r.PUT("/:provider", middleware.BodyLimit(16<<10), handle(auth.SaveExternalLoginProvider))
	})

	// 管理员可以查看和解除指定成员的第三方账号绑定。
	admins.Route("/users/:id/external-identities", func(r *Router) {
		r.GET("", handle(auth.UserExternalIdentities))
		r.DELETE("/:provider", handle(auth.UnbindUserExternalIdentity))
	})

	// 服务过期后仍允许管理员查看账单和积分，提交咨询需要服务有效。
	verified.Route("/billing", func(r *Router) {
		r.Use(middleware.RequireOrgAdmin)
		r.GET("", handle(admin.Mine))
		r.GET("/credits", handle(admin.Entries))
	})
	admins.POST("/billing/requests", middleware.BodyLimit(8192), handle(admin.Inquire))
}
