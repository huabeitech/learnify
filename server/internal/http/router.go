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
	"learnify/server/internal/pkg/constant"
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
	signedIn := org.Group("", middleware.AuthenticateOrg)
	verified := signedIn.Group("", middleware.RequirePasswordChanged)
	active := verified.Group("", middleware.RequireActiveService)
	learning := verified.Group("", middleware.RequireLearnerAccess)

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

		session := signedIn.Group("/auth")
		session.GET("/me", handle(auth.Me))
		session.POST("/logout", handle(auth.Logout))
		session.PUT("/password", handle(auth.ChangePassword))

		profile := active.Group("/auth")
		profile.PUT("/avatar", handle(auth.UpdateAvatar))
		profile.GET("/avatar/:id", handle(auth.Avatar))
		profile.PUT("/profile", handle(auth.UpdateProfile))
		profile.GET("/username-available", handle(auth.UsernameAvailable))

		admins := active.Group("", middleware.RequireOrgAdmin)
		settings := admins.Group("/login-providers")
		settings.GET("", handle(auth.ExternalLoginSettings))
		settings.PUT(
			"/:provider",
			middleware.BodyLimit(16<<10),
			handle(auth.SaveExternalLoginProvider),
		)
		bindings := admins.Group("/users/:id/external-identities")
		bindings.GET("", handle(auth.UserExternalIdentities))
		bindings.DELETE("/:provider", handle(auth.UnbindUserExternalIdentity))

		billing := verified.Group("/billing", middleware.RequireOrgAdmin)
		billing.GET("", handle(admin.Mine))
		billing.GET("/credits", handle(admin.Entries))
		admins.POST("/billing/requests", middleware.BodyLimit(8192), handle(admin.Inquire))
	}

	{
		adminAPI := api.Group("/admin")
		adminAPI.POST("/auth/login", handle(auth.AdminLogin))
		adminProtected := adminAPI.Group(
			"",
			middleware.AuthenticateAdmin,
			middleware.RequirePasswordChanged,
		)
		adminProtected.GET("/auth/me", handle(auth.Me))
		adminProtected.POST("/auth/logout", handle(auth.AdminLogout))
		adminProtected.PUT("/auth/password", handle(auth.AdminChangePassword))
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
		adminProtected.GET("/token-stats", handle(admin.TokenStats))
		adminProtected.POST(
			"/organizations/:id/billing/resolve",
			middleware.BodyLimit(4096),
			handle(admin.ResolveRequest),
		)
		adminProtected.GET("/organizations/:id/billing", handle(admin.Billing))
		adminProtected.POST("/organizations/:id/billing", handle(admin.Billing))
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
		registerManagementRoutes(managementGroups(active))
		learning.GET("/my-certificates", handle(training.MyCertificates))
		learning.GET("/certificate-check/:token", handle(training.VerifyCertificate))
		org.GET("/public-certificates/:token", handle(training.VerifyCertificate))
		learning.GET("/learner-home/schedule", handle(training.HomeSchedule))
		learning.GET("/learning-overview", handle(training.LearningOverview))
		learning.GET("/learner-home/courses", handle(training.HomeCourses))
		courseLearning := learning.Group("/courses")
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
		learnerExams := learning.Group("/exams")
		learnerExams.GET("", handle(training.LearnerExams))
		learnerExams.GET("/:id", handle(training.LearnerExam))
		learnerExams.POST("/:id/start", handle(training.StartLearnerExam))

		// 已开始的考试按原截止时间继续作答，结果查询也保留原有豁免。
		attempts := verified.Group("/exams/:id/attempts/:attemptId")
		attempts.GET("/blank-results", handle(training.LearnerExamResults(true)))
		attempts.GET("/results", handle(training.LearnerExamResults(false)))
		attempts.POST("/window", handle(training.SyncExamWindow))
		attempts.PUT("/current-question", handle(training.SaveLearnerExamCurrentQuestion))
		attempts.PUT("/answers/:itemId", handle(training.SaveLearnerExamAnswer))
		attempts.POST("/submit", handle(training.SubmitLearnerExam))

		practices := learning.Group("/practices")
		practices.GET("", handle(training.Practices(true)))
		learning.GET("/exam-records", handle(training.ExamRecords))
		learning.GET("/practice-records", handle(training.PracticeRecords))
		reviews := learning.Group("/practice-reviews")
		reviews.GET("", handle(training.Reviews(false)))
		reviews.GET("/session", handle(training.Reviews(true)))
		reviews.GET("/:item", handle(training.ReviewDetail))
		reviews.PUT("/:item/:action", handle(training.UpdateReview))
		reviews.POST("/answers", handle(training.SubmitReview))
		practices.GET("/:id", handle(training.Practice(true)))
		practices.GET("/:id/study", handle(training.StudyPractice))
		practices.POST("/:id/start", handle(training.StartPractice))
		practices.POST("/:id/answers", handle(training.SubmitPractice))
		practices.POST("/:id/rounds", handle(training.RestartPractice))
		if config.Scorm().PlayerOrigin != "" {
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
	}
	return scorm.WithPlayer(router)
}

type permissionGroup func(first constant.PermissionDefinition, others ...constant.PermissionDefinition) *gin.RouterGroup

func managementGroups(active *gin.RouterGroup) permissionGroup {
	return func(first constant.PermissionDefinition, others ...constant.PermissionDefinition) *gin.RouterGroup {
		return active.Group("", middleware.RequireAnyPermission(first, others...))
	}
}

// Management routes must select a permission group before registering handlers.
func registerManagementRoutes(require permissionGroup) {
	workbench := require(
		constant.PermissionCertificateManage,
		constant.PermissionUserView,
		constant.PermissionRoleView,
		constant.PermissionDepartmentManage,
		constant.PermissionCourseManage,
		constant.PermissionPracticeManage,
		constant.PermissionTrainingContent,
		constant.PermissionExamManage,
		constant.PermissionExamResults,
		constant.PermissionExamGrade,
	)
	workbench.GET("/training/workbench", handle(training.Workbench))

	certificateManage := require(constant.PermissionCertificateManage)
	certificateManage.GET("/certificate-rules", handle(training.CertificateRules))
	certificateManage.POST("/certificate-rules", handle(training.SaveCertificateRules))
	certificateManage.PUT("/certificate-rules/:id", handle(training.SaveCertificateRules))
	certificateManage.DELETE("/certificate-rules/:id", handle(training.DeleteCertificateRule))
	certificateManage.POST(
		"/certificates/background",
		middleware.BodyLimit(8<<10),
		handle(training.CertificateBackground),
	)
	certificateManage.GET("/certificates", handle(training.Certificates))
	certificateManage.POST(
		"/certificates",
		middleware.BodyLimit(3<<20),
		handle(training.SaveCertificate),
	)
	certificateManage.DELETE("/certificates/:id", handle(training.DeleteCertificate))
	certificateManage.GET("/certificates/options", handle(training.CertificateOptions))
	certificateManage.POST(
		"/certificates/:id/award",
		middleware.BodyLimit(512<<10),
		handle(training.Award),
	)
	certificateManage.GET("/certificate-export", handle(training.ExportCertificates))
	certificateManage.GET("/certificate-issues", handle(training.CertificateIssues))
	certificateManage.POST(
		"/certificate-issues/:id/revoke",
		middleware.BodyLimit(512<<10),
		handle(training.RevokeCertificate),
	)

	examList := require(
		constant.PermissionExamManage,
		constant.PermissionExamResults,
		constant.PermissionExamGrade,
	)
	examList.GET("/training/exams", handle(training.Exams))

	examManage := require(constant.PermissionExamManage)
	examManage.POST("/training/exams", handle(training.SaveExam))
	examManage.GET("/training/exams/:id", handle(training.Exam))
	examManage.PUT("/training/exams/:id", handle(training.SaveExam))
	examManage.PATCH("/training/exams/:id/enabled", handle(training.SetExamEnabled))
	examManage.POST("/training/exams/audience-count", handle(training.ExamAudienceCount))
	examManage.POST("/training/exams/check-rules", handle(training.CheckExamRule))
	examManage.GET("/training/exams/people", handle(training.ExamPeople))
	examManage.GET("/training/exams/departments", handle(training.Departments))
	examManage.GET("/training/exams/knowledge-points", handle(training.KnowledgePoints))
	examManage.GET("/training/exams/papers", handle(training.ExamPaperOptions))
	examManage.GET("/training/exams/papers/:paperId", handle(training.ExamPaperOption))

	examRecords := require(constant.PermissionExamResults, constant.PermissionExamGrade)
	examRecords.GET("/training/exam-records", handle(training.ManagedExamRecords))
	examRecords.GET("/training/exams/:id/roster", handle(training.ExamRoster))
	examRecords.GET("/training/exams/:id/attempts/:attemptId", handle(training.ExamAttempt))
	require(constant.PermissionExamResults).GET(
		"/training/exams/:id/attempts/:attemptId/integrity",
		handle(training.ExamIntegrity),
	)
	require(constant.PermissionExamIntegrity).POST(
		"/training/exams/:id/attempts/:attemptId/integrity",
		handle(training.DecideExamIntegrity),
	)
	require(constant.PermissionExamGrade).PUT(
		"/training/exams/:id/attempts/:attemptId/review",
		handle(training.SaveExamReview),
	)

	courseManage := require(constant.PermissionCourseManage)
	courseManage.GET("/training/courses/final-papers", handle(training.FinalPapers))
	courseManage.PUT("/training/courses/:id/listed", handle(training.SetCourseListed))
	courseManage.GET("/training/course-assignments", handle(training.CourseAssignments))
	courseManage.GET("/training/course-assignments/people", handle(training.ExamPeople))
	courseManage.GET("/training/course-assignments/departments", handle(training.Departments))
	courseManage.POST(
		"/training/course-assignments/preview",
		handle(training.PreviewAssignment),
	)
	courseManage.POST("/training/course-assignments", handle(training.AssignCourse))
	courseManage.PUT("/training/course-assignments/:id", handle(training.UpdateAssignment))
	courseManage.POST(
		"/training/course-assignments/:id/revoke",
		handle(training.RevokeAssignment),
	)
	courseManage.GET(
		"/training/course-assignments/:id/members",
		handle(training.AssignmentMembers),
	)
	courseManage.POST("/training/course-assignments/:id/members", handle(training.AssignCourse))
	courseManage.DELETE(
		"/training/course-assignments/:id/members/:member",
		handle(training.RemoveAssignmentMember),
	)
	courseManage.GET("/training/course-enrollments/:id", handle(training.EnrollmentDetail))
	courseManage.GET("/training/course-enrollments", handle(training.CourseEnrollments))
	courseManage.GET("/training/course-categories", handle(training.CourseCategories))
	courseManage.POST("/training/course-categories", handle(training.CreateCourseCategory))
	courseManage.PUT("/training/course-categories/:id", handle(training.UpdateCourseCategory))
	courseManage.PUT(
		"/training/course-categories/:id/move",
		handle(training.MoveCourseCategory),
	)
	courseManage.DELETE(
		"/training/course-categories/:id",
		handle(training.DeleteCourseCategory),
	)
	courseManage.GET("/training/courses", handle(training.Courses))
	courseManage.POST("/training/courses", handle(training.CreateCourse))
	courseManage.DELETE("/training/courses/:id", handle(training.DeleteCourse))
	courseManage.GET("/training/courses/:id", handle(training.Course))
	courseManage.GET("/training/courses/:id/editable", handle(training.EditableCourse))
	courseManage.PUT("/training/courses/:id/draft", handle(training.SaveCourseDraft))
	courseManage.PUT("/training/courses/:id/category", handle(training.SetCourseCategory))
	courseManage.POST("/training/courses/:id/publish", handle(training.PublishCourse))
	courseManage.DELETE("/training/courses/:id/draft", handle(training.DiscardCourseDraft))
	courseManage.GET("/training/course-covers/:id", handle(training.CourseCover))
	courseManage.GET("/training/scorm-options", handle(training.ScormOptions))
	if config.Scorm().PlayerOrigin != "" {
		courseManage.GET("/training/courseware", handle(training.CoursewareList))
		courseManage.POST("/training/courseware", handle(training.GenerateCourseware))
		courseManage.GET("/training/courseware/:id", handle(training.Courseware))
		courseManage.DELETE("/training/courseware/:id", handle(training.Courseware))
		courseManage.POST("/training/courseware/:id/preview", handle(training.Courseware))
		courseManage.POST("/training/courseware/:id/rename", handle(training.Courseware))
		courseManage.POST("/training/courseware/:id/chat", handle(training.Courseware))
		courseManage.POST("/training/courseware/:id/package", handle(training.Courseware))
		courseManage.POST("/training/courseware/:id/cancel", handle(training.Courseware))
		courseManage.POST("/training/course-scorm-packages", handle(training.UploadScorm))
		courseManage.GET("/training/course-scorm-packages/:id", handle(training.ScormPackage))
		courseManage.GET(
			"/training/course-scorm-packages/:id/source",
			handle(training.ScormPackage),
		)
		courseManage.POST(
			"/training/course-scorm-packages/:id/retry",
			handle(training.ScormPackage),
		)
		courseManage.POST(
			"/training/course-scorm-packages/:id/preview",
			handle(training.LaunchScorm),
		)
	}
	courseManage.POST("/training/course-documents", handle(training.UploadCourseDocument))
	courseManage.GET("/training/course-documents/:id", handle(training.CourseDocument))
	courseManage.POST(
		"/training/course-documents/:id/retry",
		handle(training.RetryCourseDocument),
	)
	courseManage.GET("/training/course-documents/:id/pdf", handle(training.CourseDocumentPDF))
	courseManage.GET(
		"/training/course-documents/:id/source",
		handle(training.CourseDocumentSource),
	)
	courseManage.GET("/training/course-lessons/:id/pdf", handle(training.CoursePDF))

	practiceManage := require(constant.PermissionPracticeManage)
	practiceManage.GET("/training/practices", handle(training.Practices(false)))
	practiceManage.POST("/training/practices", handle(training.SavePractice))
	practiceManage.GET("/training/practices/:id", handle(training.Practice(false)))
	practiceManage.PUT("/training/practices/:id", handle(training.SavePractice))
	practiceManage.POST("/training/practices/:id/invite", handle(training.InvitePractice))
	practiceManage.GET("/training/practices/:id/roster", handle(training.PracticeRoster))
	practiceManage.GET("/training/practice-questions", handle(training.Questions))
	practiceManage.GET("/training/practice-people", handle(training.PracticePeople))
	practiceManage.GET("/training/practice-departments", handle(training.Departments))

	departmentRead := require(constant.PermissionDepartmentManage, constant.PermissionUserView)
	departmentRead.GET("/departments", handle(training.Departments))
	departmentRead.GET("/departments/tree", handle(training.DepartmentTree))

	departmentManage := require(constant.PermissionDepartmentManage)
	departmentManage.PUT("/departments/:id", handle(training.RenameDepartment))
	departmentManage.PUT("/departments/:id/move", handle(training.MoveDepartment))
	departmentManage.POST("/departments", handle(training.NewDepartment))

	trainingContent := require(constant.PermissionTrainingContent)
	trainingContent.GET("/training/question-generations", handle(training.QuestionStudios))
	trainingContent.POST("/training/question-generations", handle(training.QuestionStudios))
	trainingContent.GET("/training/question-generations/:id", handle(training.QuestionStudio))
	trainingContent.POST(
		"/training/question-generations/:id/edit",
		handle(training.QuestionStudio),
	)
	trainingContent.POST(
		"/training/question-generations/:id/publish",
		handle(training.QuestionStudio),
	)
	trainingContent.POST(
		"/training/question-generations/:id/cancel",
		handle(training.QuestionStudio),
	)
	trainingContent.GET("/training/question-imports", handle(training.Imports))
	trainingContent.POST("/training/question-imports", handle(training.SubmitImport))
	trainingContent.GET("/training/question-imports/template", handle(training.ImportTemplate))
	trainingContent.GET("/training/question-imports/:id/report", handle(training.ImportReport))
	trainingContent.GET("/training/questions/:id/source", handle(training.QuestionSource))
	trainingContent.POST("/training/questions/preview", handle(training.PreviewQuestion))
	trainingContent.GET("/training/questions", handle(training.Questions))
	trainingContent.GET("/training/knowledge-points", handle(training.KnowledgePoints))
	trainingContent.POST("/training/knowledge-points", handle(training.CreateKnowledgePoint))
	trainingContent.PUT("/training/knowledge-points/:id", handle(training.UpdateKnowledgePoint))
	trainingContent.PUT("/training/knowledge-points/:id/move", handle(training.MoveKnowledgePoint))
	trainingContent.DELETE("/training/knowledge-points/:id", handle(training.DeleteKnowledgePoint))
	trainingContent.POST("/training/questions", handle(training.SaveQuestions))
	trainingContent.POST("/training/paper-imports", handle(training.SubmitPaperImport))
	trainingContent.GET("/training/paper-imports", handle(training.PaperImports))
	trainingContent.GET("/training/paper-imports/:id", handle(training.PaperImport))
	trainingContent.GET("/training/paper-imports/:id/items", handle(training.PaperImportItems))
	trainingContent.GET("/training/paper-imports/:id/source", handle(training.PaperImportSource))
	trainingContent.PATCH("/training/paper-imports/:id/draft", handle(training.SavePaperImport))
	trainingContent.POST(
		"/training/paper-imports/:id/publish",
		handle(training.PublishPaperImport),
	)
	trainingContent.POST("/training/paper-imports/:id/retry", handle(training.RetryPaperImport))
	trainingContent.GET("/training/paper-categories", handle(training.PaperCategories))
	trainingContent.POST("/training/paper-categories", handle(training.CreatePaperCategory))
	trainingContent.PUT("/training/paper-categories/:id", handle(training.UpdatePaperCategory))
	trainingContent.DELETE("/training/paper-categories/:id", handle(training.DeletePaperCategory))
	trainingContent.PUT("/training/papers/:id/category", handle(training.SetPaperCategory))
	trainingContent.PUT("/training/papers/category", handle(training.SetPaperCategories))
	trainingContent.GET("/training/papers", handle(training.Papers))
	trainingContent.GET("/training/papers/:id", handle(training.Paper))
	trainingContent.GET("/training/papers/:id/pdf", handle(training.PaperPDF))
	trainingContent.POST("/training/papers", handle(training.SavePaper))
	require(constant.PermissionUserView).GET("/users", handle(auth.ListUsers))
	require(constant.PermissionUserCreate).POST("/users", handle(auth.CreateUser))
	require(constant.PermissionUserUpdate).PATCH("/users/:id", handle(auth.UpdateUser))
	require(
		constant.PermissionUserStatusUpdate,
	).PATCH("/users/:id/status", handle(auth.UpdateUserStatus))
	require(
		constant.PermissionUserPasswordReset,
	).POST("/users/:id/reset-password", handle(auth.ResetPassword))

	userRoleAssign := require(constant.PermissionUserRoleAssign)
	userRoleAssign.PUT("/users/:id/roles/:roleId", handle(auth.SetRoleMember))
	userRoleAssign.DELETE("/users/:id/roles/:roleId", handle(auth.SetRoleMember))
	userRoleAssign.PUT("/users/:id/roles", handle(auth.AssignRoles))
	userRoleAssign.GET("/roles/options", handle(auth.RoleOptions))

	roleView := require(constant.PermissionRoleView)
	roleView.GET("/roles", handle(auth.ListRoles))
	roleView.GET("/roles/:id", handle(auth.GetRole))
	roleView.GET("/roles/:id/permissions", handle(auth.RolePermissions))
	roleView.GET("/permissions", handle(auth.ListPermissions))
	require(constant.PermissionRoleCreate).POST("/roles", handle(auth.CreateRole))
	require(constant.PermissionRoleUpdate).PUT("/roles/:id", handle(auth.UpdateRole))
	require(
		constant.PermissionRolePermissionAssign,
	).PUT("/roles/:id/permissions", handle(auth.UpdateRolePermissions))
}
