package http

import (
	"io"
	"learnify/server/internal/config"
	"learnify/server/internal/pkg/scorm"
	"net/http"

	"learnify/server/internal/http/handler/admin"
	"learnify/server/internal/http/handler/agent"
	"learnify/server/internal/http/handler/auth"
	"learnify/server/internal/http/handler/system"
	"learnify/server/internal/http/handler/training"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

func NewRouter() http.Handler {
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.HandleMethodNotAllowed = true
	router.UseRawPath = true
	router.UnescapePathValues = false

	router.Use(
		middleware.RequestID,
		// middleware.Logger,
		middleware.Gzip(),
		gin.CustomRecoveryWithWriter(io.Discard, recoverPanic),
	)
	router.NoRoute(func(c *gin.Context) {
		writeError(c, httpx.NewError(httpx.CodeNotFound, "接口不存在"))
	})
	router.NoMethod(methodNotAllowed)

	agent.Routes(router)
	api := router.Group("/api/v1")
	api.GET("/system/health", handle(system.Health))
	api.POST("/public/activation/verify", middleware.BodyLimit(4096), handle(admin.Activate(false)))
	api.POST("/public/activation/confirm", middleware.BodyLimit(4096), handle(admin.Activate(true)))
	assets := api.Group("/assets")
	assets.GET("/question-view.css", handle(training.QuestionStyles))
	assets.GET("/katex/fonts/:name", handle(training.QuestionMathFont))

	org := api.Group("/org")

	{
		orgAuth := org.Group("/auth")
		orgAuth.POST("/login", handle(auth.Login))
		registration := orgAuth.Group("/registration", middleware.BodyLimit(4096))
		registration.GET("", handle(auth.RegistrationOptions))
		registration.POST("/code", handle(auth.SendRegistrationCode))
		registration.POST("/verify", handle(auth.VerifyRegistration))
		registration.POST("", handle(auth.Register))
		external := orgAuth.Group("/external")
		external.GET("/options", handle(auth.ExternalLoginOptions))
		external.POST("/start", middleware.BodyLimit(8<<10), handle(auth.StartExternalLogin))
		external.GET("/callback", handle(auth.ExternalLoginCallback))
		external.POST("/exchange", middleware.BodyLimit(8<<10), handle(auth.ExchangeExternalLogin))

		settings := org.Group(
			"/login-providers",
			middleware.AuthenticateOrg,
			middleware.RequireOrgAdmin,
		)
		settings.GET("", handle(auth.ExternalLoginSettings))
		settings.PUT(
			"/:provider",
			middleware.BodyLimit(16<<10),
			handle(auth.SaveExternalLoginProvider),
		)
		bindings := org.Group(
			"/users/:id/external-identities",
			middleware.AuthenticateOrg,
			middleware.RequireOrgAdmin,
		)
		bindings.GET("", handle(auth.UserExternalIdentities))
		bindings.DELETE("/:provider", handle(auth.UnbindUserExternalIdentity))

		orgAuth.PUT("/avatar", middleware.AuthenticateOrg, handle(auth.UpdateAvatar))
		orgAuth.GET("/avatar/:id", middleware.AuthenticateOrg, handle(auth.Avatar))
		orgAuth.PUT("/profile", middleware.AuthenticateOrg, handle(auth.UpdateProfile))
		orgAuth.GET(
			"/username-available",
			middleware.AuthenticateOrg,
			handle(auth.UsernameAvailable),
		)
		orgAuth.GET("/me", middleware.AuthenticateOrg, handle(auth.Me))
		orgAuth.POST("/logout", middleware.AuthenticateOrg, handle(auth.Logout))
		orgAuth.PUT("/password", middleware.AuthenticateOrg, handle(auth.ChangePassword))
	}

	{
		adminAPI := api.Group("/admin")
		adminAPI.POST("/auth/login", handle(auth.AdminLogin))
		adminAPI.GET("/auth/me", middleware.AuthenticateAdmin, handle(auth.Me))
		adminAPI.POST("/auth/logout", middleware.AuthenticateAdmin, handle(auth.AdminLogout))
		adminAPI.PUT(
			"/auth/password",
			middleware.AuthenticateAdmin,
			handle(auth.AdminChangePassword),
		)
		adminProtected := adminAPI.Group("", middleware.AuthenticateAdmin)
		adminProtected.GET("/overview", handle(admin.Overview))
		adminProtected.GET("/organization-options", handle(admin.OrganizationOptions))
		adminProtected.GET("/logs", handle(admin.Logs))
		adminProtected.PUT("/auth/avatar", handle(auth.UpdateAvatar))
		adminProtected.GET("/auth/avatar/:id", handle(auth.Avatar))
		adminProtected.PUT("/auth/profile", handle(admin.Profile))
		adminProtected.GET("/organizations/:id/users/:userID", handle(admin.Member))
		adminProtected.PUT("/organizations/:id/users/:userID", handle(admin.EditMember))
		adminProtected.PATCH("/organizations/:id/users/:userID/status", handle(admin.Status))
		adminProtected.GET("/users", handle(admin.ListUsers))
		adminProtected.POST("/administrators", handle(admin.CreateAdministrator))
		adminProtected.PUT("/administrators/:userID", handle(admin.EditAdministrator))
		adminProtected.POST(
			"/administrators/:userID/reset-password",
			handle(admin.ResetAdministratorPassword),
		)
		adminProtected.PATCH("/administrators/:userID/status", handle(admin.AdministratorStatus))
		adminProtected.GET("/organizations/:id/reconcile", handle(admin.Reconcile))
		adminProtected.POST("/organizations/:id/reconcile", handle(admin.Reconcile))
		adminProtected.GET("/mail-records", handle(admin.MailRecords))
		adminProtected.GET("/mail-records/:recordID", handle(admin.MailRecord))
		adminProtected.POST("/mail-records/:recordID/resend", handle(admin.ResendMail))
		activation := adminProtected.Group("/organizations/:id/users/:userID/activation")
		activation.POST("/resend", handle(admin.ChangeActivation("resend")))
		activation.PUT("/email", handle(admin.ChangeActivation("email")))
		activation.POST("/password", handle(admin.ChangeActivation("password")))
		adminProtected.GET("/plans", handle(admin.Plans))
		adminProtected.POST("/plans", handle(admin.Plans))
		adminProtected.GET("/model-rates", handle(admin.Rates))
		adminProtected.POST("/model-rates", handle(admin.Rates))
		adminProtected.GET("/organizations/:id/credits", handle(admin.Entries))
		org.GET(
			"/billing/credits",
			middleware.AuthenticateOrg,
			middleware.RequireOrgAdmin,
			handle(admin.Entries),
		)
		adminProtected.GET("/token-stats", handle(admin.TokenStats))
		org.POST(
			"/billing/requests",
			middleware.AuthenticateOrg,
			middleware.RequireOrgAdmin,
			middleware.BodyLimit(8192),
			handle(admin.Inquire),
		)
		adminProtected.POST(
			"/organizations/:id/billing/resolve",
			middleware.BodyLimit(4096),
			handle(admin.ResolveRequest),
		)
		adminProtected.GET("/organizations/:id/billing", handle(admin.Billing))
		adminProtected.POST("/organizations/:id/billing", handle(admin.Billing))
		org.GET(
			"/billing",
			middleware.AuthenticateOrg,
			middleware.RequireOrgAdmin,
			handle(admin.Mine),
		)
		adminProtected.GET("/organizations", handle(admin.ListOrganizations))
		adminProtected.POST("/organizations", handle(admin.CreateOrganization))
		adminProtected.GET("/organizations/:id", handle(admin.Organization))
		adminProtected.PATCH("/organizations/:id", handle(admin.UpdateOrganization))
		adminProtected.PATCH("/organizations/:id/status", handle(admin.SetOrganizationStatus))
		adminProtected.GET("/organizations/:id/users", handle(admin.Users))
		adminProtected.POST(
			"/organizations/:id/users/:userID/reset-password",
			handle(admin.ResetPassword),
		)
	}

	{
		orgProtected := org.Group(
			"",
			middleware.AuthenticateOrg,
			middleware.RequireOrgRoutePermission,
		)
		org.GET("/my-certificates", middleware.AuthenticateOrg, handle(training.MyCertificates))
		org.GET(
			"/certificate-check/:token",
			middleware.AuthenticateOrg,
			handle(training.VerifyCertificate),
		)
		org.GET("/public-certificates/:token", handle(training.VerifyCertificate))
		orgProtected.GET("/certificate-rules", handle(training.CertificateRules))
		orgProtected.POST("/certificate-rules", handle(training.SaveCertificateRules))
		orgProtected.PUT("/certificate-rules/:id", handle(training.SaveCertificateRules))
		orgProtected.DELETE("/certificate-rules/:id", handle(training.DeleteCertificateRule))
		orgProtected.POST(
			"/certificates/background",
			middleware.BodyLimit(8<<10),
			handle(training.CertificateBackground),
		)
		orgProtected.GET("/certificates", handle(training.Certificates))
		orgProtected.POST(
			"/certificates",
			middleware.BodyLimit(3<<20),
			handle(training.SaveCertificate),
		)
		orgProtected.DELETE("/certificates/:id", handle(training.DeleteCertificate))
		orgProtected.GET("/certificates/options", handle(training.CertificateOptions))
		orgProtected.POST(
			"/certificates/:id/award",
			middleware.BodyLimit(512<<10),
			handle(training.Award),
		)
		orgProtected.GET("/certificate-export", handle(training.ExportCertificates))
		orgProtected.GET("/certificate-issues", handle(training.CertificateIssues))
		orgProtected.POST(
			"/certificate-issues/:id/revoke",
			middleware.BodyLimit(512<<10),
			handle(training.RevokeCertificate),
		)
		orgProtected.GET("/training/exams", handle(training.Exams))
		orgProtected.POST("/training/exams", handle(training.SaveExam))
		orgProtected.GET("/training/exams/:id", handle(training.Exam))
		orgProtected.PUT("/training/exams/:id", handle(training.SaveExam))
		orgProtected.PATCH("/training/exams/:id/enabled", handle(training.SetExamEnabled))
		orgProtected.POST("/training/exams/audience-count", handle(training.ExamAudienceCount))
		orgProtected.POST("/training/exams/check-rules", handle(training.CheckExamRule))
		orgProtected.GET("/training/exams/people", handle(training.ExamPeople))
		orgProtected.GET("/training/exams/departments", handle(training.Departments))
		orgProtected.GET("/training/exams/knowledge-points", handle(training.KnowledgePoints))
		orgProtected.GET("/training/courses/final-papers", handle(training.FinalPapers))
		orgProtected.GET("/training/exams/papers", handle(training.ExamPaperOptions))
		orgProtected.GET("/training/exams/papers/:paperId", handle(training.ExamPaperOption))
		orgProtected.GET("/training/workbench", handle(training.Workbench))
		orgProtected.GET("/training/exam-records", handle(training.ManagedExamRecords))
		orgProtected.GET("/training/exams/:id/roster", handle(training.ExamRoster))
		orgProtected.GET(
			"/training/exams/:id/attempts/:attemptId/integrity",
			handle(training.ExamIntegrity),
		)
		orgProtected.POST(
			"/training/exams/:id/attempts/:attemptId/integrity",
			handle(training.DecideExamIntegrity),
		)
		orgProtected.GET("/training/exams/:id/attempts/:attemptId", handle(training.ExamAttempt))
		orgProtected.PUT(
			"/training/exams/:id/attempts/:attemptId/review",
			handle(training.SaveExamReview),
		)
		orgProtected.GET("/training/practices", handle(training.Practices(false)))
		orgProtected.POST("/training/practices", handle(training.SavePractice))
		orgProtected.GET("/training/practices/:id", handle(training.Practice(false)))
		orgProtected.PUT("/training/practices/:id", handle(training.SavePractice))
		orgProtected.POST("/training/practices/:id/invite", handle(training.InvitePractice))
		orgProtected.GET("/training/practices/:id/roster", handle(training.PracticeRoster))
		orgProtected.GET("/training/practice-questions", handle(training.Questions))
		orgProtected.GET("/training/practice-people", handle(training.PracticePeople))
		orgProtected.GET("/training/practice-departments", handle(training.Departments))
		org.GET("/learner-home/schedule", middleware.AuthenticateOrg, handle(training.HomeSchedule))
		org.GET("/learning-overview", middleware.AuthenticateOrg, handle(training.LearningOverview))
		org.GET("/learner-home/courses", middleware.AuthenticateOrg, handle(training.HomeCourses))
		courseLearning := org.Group("/courses", middleware.AuthenticateOrg)
		courseLearning.GET("/categories", handle(training.LearningCategories))
		courseLearning.GET("", handle(training.LearningList))
		for _, scope := range []string{"library", "learning"} {
			courseLearning.GET("/"+scope+"/:id", handle(training.LearningDetail(scope)))
			courseLearning.POST("/"+scope+"/:id/views", handle(training.RecordCourseView(scope)))
			courseLearning.GET("/"+scope+"/:id/cover", handle(training.LearningCover(scope)))
		}
		courseLearning.POST("/library/:id/join", handle(training.JoinCourse))
		courseLearning.POST("/learning/:id/chapters/:chapter/study", handle(training.StudyChapter))
		courseLearning.POST("/learning/:id/chapters/:chapter/open", handle(training.OpenChapter))
		courseLearning.PUT(
			"/learning/:id/chapters/:chapter/position",
			handle(training.SaveReadingPosition),
		)
		courseLearning.GET("/learning/:id/chapters/:chapter/pdf", handle(training.LearningPDF))
		orgProtected.PUT("/training/courses/:id/listed", handle(training.SetCourseListed))
		learnerExams := org.Group("/exams", middleware.AuthenticateOrg)
		learnerExams.GET("", handle(training.LearnerExams))
		learnerExams.GET("/:id", handle(training.LearnerExam))
		learnerExams.GET(
			"/:id/attempts/:attemptId/blank-results",
			handle(training.LearnerExamResults(true)),
		)
		learnerExams.GET(
			"/:id/attempts/:attemptId/results",
			handle(training.LearnerExamResults(false)),
		)
		learnerExams.POST("/:id/attempts/:attemptId/window", handle(training.SyncExamWindow))
		learnerExams.POST("/:id/start", handle(training.StartLearnerExam))
		learnerExams.PUT(
			"/:id/attempts/:attemptId/current-question",
			handle(training.SaveLearnerExamCurrentQuestion),
		)
		learnerExams.PUT(
			"/:id/attempts/:attemptId/answers/:itemId",
			handle(training.SaveLearnerExamAnswer),
		)
		learnerExams.POST("/:id/attempts/:attemptId/submit", handle(training.SubmitLearnerExam))
		learner := org.Group("/practices", middleware.AuthenticateOrg)
		learner.GET("", handle(training.Practices(true)))
		org.GET("/exam-records", middleware.AuthenticateOrg, handle(training.ExamRecords))
		org.GET("/practice-records", middleware.AuthenticateOrg, handle(training.PracticeRecords))
		reviews := org.Group("/practice-reviews", middleware.AuthenticateOrg)
		reviews.GET("", handle(training.Reviews(false)))
		reviews.GET("/session", handle(training.Reviews(true)))
		reviews.GET("/:item", handle(training.ReviewDetail))
		reviews.PUT("/:item/:action", handle(training.UpdateReview))
		reviews.POST("/answers", handle(training.SubmitReview))
		learner.GET("/:id", handle(training.Practice(true)))
		learner.GET("/:id/study", handle(training.StudyPractice))
		learner.POST("/:id/start", handle(training.StartPractice))
		learner.POST("/:id/answers", handle(training.SubmitPractice))
		learner.POST("/:id/rounds", handle(training.RestartPractice))
		orgProtected.GET("/departments", handle(training.Departments))
		orgProtected.GET("/departments/tree", handle(training.DepartmentTree))
		orgProtected.PUT("/departments/:id", handle(training.RenameDepartment))
		orgProtected.PUT("/departments/:id/move", handle(training.MoveDepartment))
		orgProtected.POST("/departments", handle(training.NewDepartment))
		orgProtected.GET("/training/question-generations", handle(training.QuestionStudios))
		orgProtected.POST("/training/question-generations", handle(training.QuestionStudios))
		orgProtected.GET("/training/question-generations/:id", handle(training.QuestionStudio))
		orgProtected.POST(
			"/training/question-generations/:id/edit",
			handle(training.QuestionStudio),
		)
		orgProtected.POST(
			"/training/question-generations/:id/publish",
			handle(training.QuestionStudio),
		)
		orgProtected.POST(
			"/training/question-generations/:id/cancel",
			handle(training.QuestionStudio),
		)
		orgProtected.GET("/training/question-imports", handle(training.Imports))
		orgProtected.POST("/training/question-imports", handle(training.SubmitImport))
		orgProtected.GET("/training/question-imports/template", handle(training.ImportTemplate))
		orgProtected.GET("/training/question-imports/:id/report", handle(training.ImportReport))
		orgProtected.GET("/training/questions/:id/source", handle(training.QuestionSource))
		orgProtected.POST("/training/questions/preview", handle(training.PreviewQuestion))
		orgProtected.GET("/training/questions", handle(training.Questions))
		orgProtected.GET("/training/knowledge-points", handle(training.KnowledgePoints))
		orgProtected.POST("/training/knowledge-points", handle(training.CreateKnowledgePoint))
		orgProtected.PUT("/training/knowledge-points/:id", handle(training.UpdateKnowledgePoint))
		orgProtected.PUT("/training/knowledge-points/:id/move", handle(training.MoveKnowledgePoint))
		orgProtected.DELETE("/training/knowledge-points/:id", handle(training.DeleteKnowledgePoint))
		orgProtected.POST("/training/questions", handle(training.SaveQuestions))
		orgProtected.GET("/training/course-assignments", handle(training.CourseAssignments))
		orgProtected.GET("/training/course-assignments/people", handle(training.ExamPeople))
		orgProtected.GET("/training/course-assignments/departments", handle(training.Departments))
		orgProtected.POST(
			"/training/course-assignments/preview",
			handle(training.PreviewAssignment),
		)
		orgProtected.POST("/training/course-assignments", handle(training.AssignCourse))
		orgProtected.PUT("/training/course-assignments/:id", handle(training.UpdateAssignment))
		orgProtected.POST(
			"/training/course-assignments/:id/revoke",
			handle(training.RevokeAssignment),
		)
		orgProtected.GET(
			"/training/course-assignments/:id/members",
			handle(training.AssignmentMembers),
		)
		orgProtected.POST("/training/course-assignments/:id/members", handle(training.AssignCourse))
		orgProtected.DELETE(
			"/training/course-assignments/:id/members/:member",
			handle(training.RemoveAssignmentMember),
		)
		orgProtected.GET("/training/course-enrollments/:id", handle(training.EnrollmentDetail))
		orgProtected.GET("/training/course-enrollments", handle(training.CourseEnrollments))
		orgProtected.GET("/training/course-categories", handle(training.CourseCategories))
		orgProtected.POST("/training/course-categories", handle(training.CreateCourseCategory))
		orgProtected.PUT("/training/course-categories/:id", handle(training.UpdateCourseCategory))
		orgProtected.PUT(
			"/training/course-categories/:id/move",
			handle(training.MoveCourseCategory),
		)
		orgProtected.DELETE(
			"/training/course-categories/:id",
			handle(training.DeleteCourseCategory),
		)
		orgProtected.GET("/training/courses", handle(training.Courses))
		orgProtected.POST("/training/courses", handle(training.CreateCourse))
		orgProtected.DELETE("/training/courses/:id", handle(training.DeleteCourse))
		orgProtected.GET("/training/courses/:id", handle(training.Course))
		orgProtected.GET("/training/courses/:id/editable", handle(training.EditableCourse))
		orgProtected.PUT("/training/courses/:id/draft", handle(training.SaveCourseDraft))
		orgProtected.PUT("/training/courses/:id/category", handle(training.SetCourseCategory))
		orgProtected.POST("/training/courses/:id/publish", handle(training.PublishCourse))
		orgProtected.DELETE("/training/courses/:id/draft", handle(training.DiscardCourseDraft))
		orgProtected.GET("/training/course-covers/:id", handle(training.CourseCover))
		orgProtected.GET("/training/scorm-options", handle(training.ScormOptions))
		if config.Scorm().PlayerOrigin != "" {
			orgProtected.GET("/training/courseware", handle(training.CoursewareList))
			orgProtected.POST("/training/courseware", handle(training.GenerateCourseware))
			orgProtected.GET("/training/courseware/:id", handle(training.Courseware))
			orgProtected.DELETE("/training/courseware/:id", handle(training.Courseware))
			orgProtected.POST("/training/courseware/:id/preview", handle(training.Courseware))
			orgProtected.POST("/training/courseware/:id/rename", handle(training.Courseware))
			orgProtected.POST("/training/courseware/:id/chat", handle(training.Courseware))
			orgProtected.POST("/training/courseware/:id/package", handle(training.Courseware))
			orgProtected.POST("/training/courseware/:id/cancel", handle(training.Courseware))
			orgProtected.POST("/training/course-scorm-packages", handle(training.UploadScorm))
			orgProtected.GET("/training/course-scorm-packages/:id", handle(training.ScormPackage))
			orgProtected.GET(
				"/training/course-scorm-packages/:id/source",
				handle(training.ScormPackage),
			)
			orgProtected.POST(
				"/training/course-scorm-packages/:id/retry",
				handle(training.ScormPackage),
			)
			orgProtected.POST(
				"/training/course-scorm-packages/:id/preview",
				handle(training.LaunchScorm),
			)
			courseLearning.POST(
				"/learning/:id/chapters/:chapter/scorm/launch",
				handle(training.LaunchScorm),
			)
			courseLearning.PUT(
				"/learning/:id/chapters/:chapter/scorm/progress",
				middleware.BodyLimit(3<<20),
				handle(training.SaveScorm),
			)
		}
		orgProtected.POST("/training/course-documents", handle(training.UploadCourseDocument))
		orgProtected.GET("/training/course-documents/:id", handle(training.CourseDocument))
		orgProtected.POST(
			"/training/course-documents/:id/retry",
			handle(training.RetryCourseDocument),
		)
		orgProtected.GET("/training/course-documents/:id/pdf", handle(training.CourseDocumentPDF))
		orgProtected.GET(
			"/training/course-documents/:id/source",
			handle(training.CourseDocumentSource),
		)
		orgProtected.GET("/training/course-lessons/:id/pdf", handle(training.CoursePDF))
		orgProtected.POST("/training/paper-imports", handle(training.SubmitPaperImport))
		orgProtected.GET("/training/paper-imports", handle(training.PaperImports))
		orgProtected.GET("/training/paper-imports/:id", handle(training.PaperImport))
		orgProtected.GET("/training/paper-imports/:id/items", handle(training.PaperImportItems))
		orgProtected.GET("/training/paper-imports/:id/source", handle(training.PaperImportSource))
		orgProtected.PATCH("/training/paper-imports/:id/draft", handle(training.SavePaperImport))
		orgProtected.POST(
			"/training/paper-imports/:id/publish",
			handle(training.PublishPaperImport),
		)
		orgProtected.POST("/training/paper-imports/:id/retry", handle(training.RetryPaperImport))
		orgProtected.GET("/training/paper-categories", handle(training.PaperCategories))
		orgProtected.POST("/training/paper-categories", handle(training.CreatePaperCategory))
		orgProtected.PUT("/training/paper-categories/:id", handle(training.UpdatePaperCategory))
		orgProtected.DELETE("/training/paper-categories/:id", handle(training.DeletePaperCategory))
		orgProtected.PUT("/training/papers/:id/category", handle(training.SetPaperCategory))
		orgProtected.PUT("/training/papers/category", handle(training.SetPaperCategories))
		orgProtected.GET("/training/papers", handle(training.Papers))
		orgProtected.GET("/training/papers/:id", handle(training.Paper))
		orgProtected.GET("/training/papers/:id/pdf", handle(training.PaperPDF))
		orgProtected.POST("/training/papers", handle(training.SavePaper))
		orgProtected.GET("/users", handle(auth.ListUsers))
		orgProtected.POST("/users", handle(auth.CreateUser))
		orgProtected.PATCH("/users/:id", handle(auth.UpdateUser))
		orgProtected.PATCH("/users/:id/status", handle(auth.UpdateUserStatus))
		orgProtected.POST("/users/:id/reset-password", handle(auth.ResetPassword))
		orgProtected.PUT("/users/:id/roles/:roleId", handle(auth.SetRoleMember))
		orgProtected.DELETE("/users/:id/roles/:roleId", handle(auth.SetRoleMember))
		orgProtected.PUT("/users/:id/roles", handle(auth.AssignRoles))
		orgProtected.GET("/roles", handle(auth.ListRoles))
		orgProtected.GET("/roles/options", handle(auth.RoleOptions))
		orgProtected.POST("/roles", handle(auth.CreateRole))
		orgProtected.GET("/roles/:id", handle(auth.GetRole))
		orgProtected.GET("/roles/:id/permissions", handle(auth.RolePermissions))
		orgProtected.PUT("/roles/:id", handle(auth.UpdateRole))
		orgProtected.PUT("/roles/:id/permissions", handle(auth.UpdateRolePermissions))
		orgProtected.GET("/permissions", handle(auth.ListPermissions))
	}
	return scorm.WithPlayer(router)
}
