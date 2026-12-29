package http

import (
	"learnify/server/internal/config"
	"learnify/server/internal/http/handler/auth"
	"learnify/server/internal/http/handler/training"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"

	"github.com/gin-gonic/gin"
)

// 组织管理端的每组路由都需要声明至少一个权限，多个权限满足其一即可。
type managementRoutes struct {
	org *gin.RouterGroup
}

// protectedGroup 在组织路由上挂载权限检查，后续子分组继承同一组权限要求。
func (r managementRoutes) protectedGroup(
	path string,
	first constant.PermissionDefinition,
	others ...constant.PermissionDefinition,
) *gin.RouterGroup {
	return r.org.Group(path, middleware.RequireAnyPermission(first, others...))
}

// registerManagementRoutes 按业务模块注册组织管理端接口，入口已校验组织身份、初始密码和服务状态。
func registerManagementRoutes(active *gin.RouterGroup) {
	routes := managementRoutes{org: active}
	routes.workbench()
	routes.members()
	routes.roles()
	routes.departments()
	routes.courses()
	routes.questions()
	routes.papers()
	routes.practices()
	routes.exams()
	routes.certificates()
}

// workbench 注册工作台入口。具备下列任一权限即可进入，具体数据按成员权限筛选。
func (r managementRoutes) workbench() {
	workbench := r.protectedGroup(
		"/training",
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
	workbench.GET("/workbench", handle(training.Workbench))
}

// members 管理组织成员。查看、新增、编辑、启停和重置密码分别授权。
func (r managementRoutes) members() {
	view := r.protectedGroup("/users", constant.PermissionUserView)
	view.GET("", handle(auth.ListUsers))

	create := r.protectedGroup("/users", constant.PermissionUserCreate)
	create.POST("", handle(auth.CreateUser))

	update := r.protectedGroup("/users", constant.PermissionUserUpdate)
	update.PATCH("/:id", handle(auth.UpdateUser))

	status := r.protectedGroup("/users", constant.PermissionUserStatusUpdate)
	status.PATCH("/:id/status", handle(auth.UpdateUserStatus))

	passwords := r.protectedGroup("/users", constant.PermissionUserPasswordReset)
	passwords.POST("/:id/reset-password", handle(auth.ResetPassword))

	// 查询可分配角色与增删成员角色共用角色分配权限。
	assignments := r.protectedGroup("", constant.PermissionUserRoleAssign)
	assignments.GET("/roles/options", handle(auth.RoleOptions))
	assignments.PUT("/users/:id/roles", handle(auth.AssignRoles))
	assignments.PUT("/users/:id/roles/:roleId", handle(auth.SetRoleMember))
	assignments.DELETE("/users/:id/roles/:roleId", handle(auth.SetRoleMember))
}

// roles 管理角色及其权限。编辑角色信息和修改授权范围分开校验。
func (r managementRoutes) roles() {
	// 查看角色时可读取角色详情、已分配权限和完整权限目录。
	view := r.protectedGroup("", constant.PermissionRoleView)
	view.GET("/roles", handle(auth.ListRoles))
	view.GET("/roles/:id", handle(auth.GetRole))
	view.GET("/roles/:id/permissions", handle(auth.RolePermissions))
	view.GET("/permissions", handle(auth.ListPermissions))

	create := r.protectedGroup("/roles", constant.PermissionRoleCreate)
	create.POST("", handle(auth.CreateRole))

	update := r.protectedGroup("/roles", constant.PermissionRoleUpdate)
	update.PUT("/:id", handle(auth.UpdateRole))

	permissions := r.protectedGroup("/roles", constant.PermissionRolePermissionAssign)
	permissions.PUT("/:id/permissions", handle(auth.UpdateRolePermissions))
}

// departments 管理部门和部门树。查看成员也需要读取部门，新增、改名和移动仅限部门管理权限。
func (r managementRoutes) departments() {
	departmentRead := r.protectedGroup(
		"/departments",
		constant.PermissionDepartmentManage,
		constant.PermissionUserView,
	)
	departmentRead.GET("", handle(training.Departments))
	departmentRead.GET("/tree", handle(training.DepartmentTree))

	departmentManage := r.protectedGroup("/departments", constant.PermissionDepartmentManage)
	departmentManage.PUT("/:id", handle(training.RenameDepartment))
	departmentManage.PUT("/:id/move", handle(training.MoveDepartment))
	departmentManage.POST("", handle(training.NewDepartment))
}

// courses 注册课程编排、分类、指派、学习记录和课件资源接口。
func (r managementRoutes) courses() {
	api := r.protectedGroup("/training", constant.PermissionCourseManage)

	// 维护课程草稿、结课试卷选项、发布和上下架。
	courses := api.Group("/courses")
	courses.GET("", handle(training.Courses))
	courses.POST("", handle(training.CreateCourse))
	courses.GET("/:id", handle(training.Course))
	courses.DELETE("/:id", handle(training.DeleteCourse))
	courses.GET("/final-papers", handle(training.FinalPapers))
	courses.PUT("/:id/category", handle(training.SetCourseCategory))
	courses.PUT("/:id/draft", handle(training.SaveCourseDraft))
	courses.DELETE("/:id/draft", handle(training.DiscardCourseDraft))
	courses.GET("/:id/editable", handle(training.EditableCourse))
	courses.PUT("/:id/listed", handle(training.SetCourseListed))
	courses.POST("/:id/publish", handle(training.PublishCourse))

	// 维护课程分类及其层级关系。
	categories := api.Group("/course-categories")
	categories.GET("", handle(training.CourseCategories))
	categories.POST("", handle(training.CreateCourseCategory))
	categories.PUT("/:id", handle(training.UpdateCourseCategory))
	categories.DELETE("/:id", handle(training.DeleteCourseCategory))
	categories.PUT("/:id/move", handle(training.MoveCourseCategory))

	// 选择指派对象、预览范围、下发或撤销指派，并调整指派成员。
	assignments := api.Group("/course-assignments")
	assignments.GET("", handle(training.CourseAssignments))
	assignments.POST("", handle(training.AssignCourse))
	assignments.PUT("/:id", handle(training.UpdateAssignment))
	assignments.GET("/departments", handle(training.Departments))
	assignments.GET("/people", handle(training.ExamPeople))
	assignments.POST("/preview", handle(training.PreviewAssignment))
	assignments.GET("/:id/members", handle(training.AssignmentMembers))
	assignments.POST("/:id/members", handle(training.AssignCourse))
	assignments.POST("/:id/revoke", handle(training.RevokeAssignment))
	assignments.DELETE("/:id/members/:member", handle(training.RemoveAssignmentMember))

	// 查询学员的课程学习记录和学习明细。
	enrollments := api.Group("/course-enrollments")
	enrollments.GET("", handle(training.CourseEnrollments))
	enrollments.GET("/:id", handle(training.EnrollmentDetail))

	// 上传课程文档、重试转换、查看原文件和转换后的 PDF。
	documents := api.Group("/course-documents")
	documents.POST("", handle(training.UploadCourseDocument))
	documents.GET("/:id", handle(training.CourseDocument))
	documents.GET("/:id/pdf", handle(training.CourseDocumentPDF))
	documents.POST("/:id/retry", handle(training.RetryCourseDocument))
	documents.GET("/:id/source", handle(training.CourseDocumentSource))

	api.GET("/course-covers/:id", handle(training.CourseCover))
	api.GET("/course-lessons/:id/pdf", handle(training.CoursePDF))

	// 始终允许查询 SCORM 配置选项，配置播放器后才注册课件制作和包管理接口。
	api.GET("/scorm-options", handle(training.ScormOptions))
	if config.Scorm().PlayerOrigin != "" {
		registerCoursewareRoutes(api)
	}
}

// registerCoursewareRoutes 注册 AI 课件制作和 SCORM 包管理接口，沿用课程管理权限。
func registerCoursewareRoutes(api *gin.RouterGroup) {
	// 管理 AI 课件生成任务，支持对话修改、预览、打包和取消。
	courseware := api.Group("/courseware")
	courseware.GET("", handle(training.CoursewareList))
	courseware.POST("", handle(training.GenerateCourseware))
	courseware.GET("/:id", handle(training.Courseware))
	courseware.DELETE("/:id", handle(training.Courseware))
	courseware.POST("/:id/cancel", handle(training.Courseware))
	courseware.POST("/:id/chat", handle(training.Courseware))
	courseware.POST("/:id/package", handle(training.Courseware))
	courseware.POST("/:id/preview", handle(training.Courseware))
	courseware.POST("/:id/rename", handle(training.Courseware))

	// 上传 SCORM 包、查询处理结果、重试和预览。
	packages := api.Group("/course-scorm-packages")
	packages.POST("", handle(training.UploadScorm))
	packages.GET("/:id", handle(training.ScormPackage))
	packages.POST("/:id/preview", handle(training.LaunchScorm))
	packages.POST("/:id/retry", handle(training.ScormPackage))
	packages.GET("/:id/source", handle(training.ScormPackage))
}

// questions 管理试题、知识点、题库导入和 AI 出题。
func (r managementRoutes) questions() {
	api := r.protectedGroup("/training", constant.PermissionTrainingContent)

	questions := api.Group("/questions")
	questions.GET("", handle(training.Questions))
	questions.POST("", handle(training.SaveQuestions))
	questions.POST("/preview", handle(training.PreviewQuestion))
	questions.GET("/:id/source", handle(training.QuestionSource))

	// 维护知识点及其层级关系。
	knowledge := api.Group("/knowledge-points")
	knowledge.GET("", handle(training.KnowledgePoints))
	knowledge.POST("", handle(training.CreateKnowledgePoint))
	knowledge.PUT("/:id", handle(training.UpdateKnowledgePoint))
	knowledge.DELETE("/:id", handle(training.DeleteKnowledgePoint))
	knowledge.PUT("/:id/move", handle(training.MoveKnowledgePoint))

	// 下载导入模板、提交题库导入任务和查看导入报告。
	imports := api.Group("/question-imports")
	imports.GET("", handle(training.Imports))
	imports.POST("", handle(training.SubmitImport))
	imports.GET("/template", handle(training.ImportTemplate))
	imports.GET("/:id/report", handle(training.ImportReport))

	// 创建 AI 出题任务，编辑、发布或取消生成的草稿。
	generation := api.Group("/question-generations")
	generation.GET("", handle(training.QuestionStudios))
	generation.POST("", handle(training.QuestionStudios))
	generation.GET("/:id", handle(training.QuestionStudio))
	generation.POST("/:id/cancel", handle(training.QuestionStudio))
	generation.POST("/:id/edit", handle(training.QuestionStudio))
	generation.POST("/:id/publish", handle(training.QuestionStudio))
}

// papers 管理试卷、试卷分类和导入任务，与题库共用内容维护权限。
func (r managementRoutes) papers() {
	api := r.protectedGroup("/training", constant.PermissionTrainingContent)

	// 查询和保存试卷，查看试卷 PDF，单独或批量调整分类。
	papers := api.Group("/papers")
	papers.GET("", handle(training.Papers))
	papers.POST("", handle(training.SavePaper))
	papers.GET("/:id", handle(training.Paper))
	papers.PUT("/category", handle(training.SetPaperCategories))
	papers.PUT("/:id/category", handle(training.SetPaperCategory))
	papers.GET("/:id/pdf", handle(training.PaperPDF))

	categories := api.Group("/paper-categories")
	categories.GET("", handle(training.PaperCategories))
	categories.POST("", handle(training.CreatePaperCategory))
	categories.PUT("/:id", handle(training.UpdatePaperCategory))
	categories.DELETE("/:id", handle(training.DeletePaperCategory))

	// 核对导入原件和试题明细，修改草稿、发布或重试导入。
	imports := api.Group("/paper-imports")
	imports.GET("", handle(training.PaperImports))
	imports.POST("", handle(training.SubmitPaperImport))
	imports.GET("/:id", handle(training.PaperImport))
	imports.PATCH("/:id/draft", handle(training.SavePaperImport))
	imports.GET("/:id/items", handle(training.PaperImportItems))
	imports.POST("/:id/publish", handle(training.PublishPaperImport))
	imports.POST("/:id/retry", handle(training.RetryPaperImport))
	imports.GET("/:id/source", handle(training.PaperImportSource))
}

// practices 管理练习的创建、编辑、邀请和参与名单。
func (r managementRoutes) practices() {
	api := r.protectedGroup("/training", constant.PermissionPracticeManage)

	practices := api.Group("/practices")
	practices.GET("", handle(training.Practices(false)))
	practices.POST("", handle(training.SavePractice))
	practices.GET("/:id", handle(training.Practice(false)))
	practices.PUT("/:id", handle(training.SavePractice))
	practices.POST("/:id/invite", handle(training.InvitePractice))
	practices.GET("/:id/roster", handle(training.PracticeRoster))

	// 配置练习所需的部门、人员和试题选项沿用练习管理权限。
	api.GET("/practice-departments", handle(training.Departments))
	api.GET("/practice-people", handle(training.PracticePeople))
	api.GET("/practice-questions", handle(training.Questions))
}

// exams 按考试管理、成绩查看、异常复核和阅卷职责划分接口。
func (r managementRoutes) exams() {
	// 考试列表供考试管理、查分和阅卷共用，创建和修改考试另行授权。
	examList := r.protectedGroup(
		"/training/exams",
		constant.PermissionExamManage,
		constant.PermissionExamResults,
		constant.PermissionExamGrade,
	)
	examList.GET("", handle(training.Exams))

	examManage := r.protectedGroup("/training/exams", constant.PermissionExamManage)
	examManage.POST("", handle(training.SaveExam))
	examManage.GET("/:id", handle(training.Exam))
	examManage.PUT("/:id", handle(training.SaveExam))
	examManage.PATCH("/:id/enabled", handle(training.SetExamEnabled))
	examManage.POST("/audience-count", handle(training.ExamAudienceCount))
	examManage.POST("/check-rules", handle(training.CheckExamRule))
	examManage.GET("/people", handle(training.ExamPeople))
	examManage.GET("/departments", handle(training.Departments))
	examManage.GET("/knowledge-points", handle(training.KnowledgePoints))
	examManage.GET("/papers", handle(training.ExamPaperOptions))
	examManage.GET("/papers/:paperId", handle(training.ExamPaperOption))

	// 查分和阅卷都需要读取考试记录、应考名单和答卷详情。
	records := r.protectedGroup(
		"/training",
		constant.PermissionExamResults,
		constant.PermissionExamGrade,
	)
	records.GET("/exam-records", handle(training.ManagedExamRecords))
	records.GET("/exams/:id/roster", handle(training.ExamRoster))
	records.GET("/exams/:id/attempts/:attemptId", handle(training.ExamAttempt))

	// 同一份答卷的异常记录查看、异常裁定和阅卷评分分别校验权限。
	const attempt = "/training/exams/:id/attempts/:attemptId"
	results := r.protectedGroup(attempt, constant.PermissionExamResults)
	results.GET("/integrity", handle(training.ExamIntegrity))

	integrity := r.protectedGroup(attempt, constant.PermissionExamIntegrity)
	integrity.POST("/integrity", handle(training.DecideExamIntegrity))

	grading := r.protectedGroup(attempt, constant.PermissionExamGrade)
	grading.PUT("/review", handle(training.SaveExamReview))
}

// certificates 管理证书、发放规则、发放记录和导出。
func (r managementRoutes) certificates() {
	api := r.protectedGroup("", constant.PermissionCertificateManage)

	api.GET("/certificate-export", handle(training.ExportCertificates))
	// 维护证书和背景图，查询发放选项并手动发放证书。
	certificates := api.Group("/certificates")
	certificates.GET("", handle(training.Certificates))
	certificates.POST("", middleware.BodyLimit(3<<20), handle(training.SaveCertificate))
	certificates.DELETE("/:id", handle(training.DeleteCertificate))
	certificates.POST(
		"/background",
		middleware.BodyLimit(8<<10),
		handle(training.CertificateBackground),
	)
	certificates.GET("/options", handle(training.CertificateOptions))
	certificates.POST("/:id/award", middleware.BodyLimit(512<<10), handle(training.Award))

	// 配置和维护自动发放规则。
	rules := api.Group("/certificate-rules")
	rules.GET("", handle(training.CertificateRules))
	rules.POST("", handle(training.SaveCertificateRules))
	rules.PUT("/:id", handle(training.SaveCertificateRules))
	rules.DELETE("/:id", handle(training.DeleteCertificateRule))

	// 查询发放记录，按记录撤销已发放的证书。
	issues := api.Group("/certificate-issues")
	issues.GET("", handle(training.CertificateIssues))
	issues.POST("/:id/revoke", middleware.BodyLimit(512<<10), handle(training.RevokeCertificate))
}
