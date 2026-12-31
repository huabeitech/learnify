package http

import (
	"learnify/server/internal/config"
	"learnify/server/internal/http/handler/auth"
	"learnify/server/internal/http/handler/training"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"
)

// registerManagementRoutes 按业务模块注册组织管理端接口，入口已校验组织身份、初始密码和服务状态。
func registerManagementRoutes(r *Router) {
	// 组织管理端的每组路由都需要声明至少一个权限，多个权限满足其一即可。
	r = r.Management()
	r.Route("/users", registerMembers)
	// 邀请允许直接创建组织成员，与手动新增用户共用权限。
	r.Require(constant.PermissionUserCreate).Route("/invitations", func(r *Router) {
		r.GET("/options", handle(auth.InvitationOptions))
		r.GET("", handle(auth.Invitations))
		r.POST("", handle(auth.CreateInvitation))
		r.GET("/:id/members", handle(auth.InvitationMembers))
		r.POST("/:id/revoke", handle(auth.RevokeInvitation))
	})
	r.Route("/roles", registerRoles)
	r.Require(constant.PermissionRoleView).GET("/permissions", handle(auth.ListPermissions))
	r.Route("/departments", registerDepartments)
	registerCertificates(r)

	r.Route("/training", func(r *Router) {
		registerWorkbench(r)
		registerCourses(r)
		registerQuestions(r)
		registerPapers(r)
		registerPractices(r)
		registerExams(r)
	})
}

// registerWorkbench 注册工作台入口。具备下列任一权限即可进入，具体数据按成员权限筛选。
func registerWorkbench(r *Router) {
	workbench := r.Require(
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

// registerMembers 管理组织成员。查看、新增、编辑、启停和重置密码分别授权。
func registerMembers(r *Router) {
	r.Require(constant.PermissionUserView).GET("", handle(auth.ListUsers))
	r.Require(constant.PermissionUserCreate).POST("", handle(auth.CreateUser))

	r.Route("/:id", func(r *Router) {
		r.Require(constant.PermissionUserView).GET("/avatar", handle(auth.MemberAvatar))
		r.Require(constant.PermissionUserUpdate).PATCH("", handle(auth.UpdateUser))
		r.Require(constant.PermissionUserStatusUpdate).
			PATCH("/status", handle(auth.UpdateUserStatus))
		r.Require(constant.PermissionUserPasswordReset).
			POST("/reset-password", handle(auth.ResetPassword))

		// 查询可分配角色与增删成员角色共用角色分配权限。
		r.Require(constant.PermissionUserRoleAssign).Route("/roles", func(r *Router) {
			r.PUT("", handle(auth.AssignRoles))
			r.PUT("/:roleId", handle(auth.SetRoleMember))
			r.DELETE("/:roleId", handle(auth.SetRoleMember))
		})
	})
}

// registerRoles 管理角色及其权限。编辑角色信息和修改授权范围分开校验。
func registerRoles(r *Router) {
	// 查看角色时可读取角色详情、已分配权限和完整权限目录。
	r.Require(constant.PermissionRoleView).GET("", handle(auth.ListRoles))
	r.Require(constant.PermissionRoleCreate).POST("", handle(auth.CreateRole))
	r.Require(constant.PermissionUserRoleAssign).GET("/options", handle(auth.RoleOptions))

	r.Route("/:id", func(r *Router) {
		r.Require(constant.PermissionRoleView).GET("", handle(auth.GetRole))
		r.Require(constant.PermissionRoleUpdate).PUT("", handle(auth.UpdateRole))
		r.Require(constant.PermissionRoleView).GET("/permissions", handle(auth.RolePermissions))
		r.Require(constant.PermissionRolePermissionAssign).
			PUT("/permissions", handle(auth.UpdateRolePermissions))
	})
}

// registerDepartments 管理部门和部门树。查看成员也需要读取部门，新增、改名和移动仅限部门管理权限。
func registerDepartments(r *Router) {
	read := r.Require(constant.PermissionDepartmentManage, constant.PermissionUserView)
	read.GET("", handle(training.Departments))
	read.GET("/tree", handle(training.DepartmentTree))

	manage := r.Require(constant.PermissionDepartmentManage)
	manage.POST("", handle(training.NewDepartment))
	manage.PUT("/:id", handle(training.RenameDepartment))
	manage.PUT("/:id/move", handle(training.MoveDepartment))
}

// registerCourses 注册课程编排、分类、指派、学习记录和课件资源接口。
func registerCourses(r *Router) {
	api := r.Require(constant.PermissionCourseManage)

	// 维护课程草稿、结课试卷选项、发布和上下架。
	api.Route("/courses", func(r *Router) {
		r.GET("", handle(training.Courses))
		r.POST("", handle(training.CreateCourse))
		r.GET("/:id", handle(training.Course))
		r.DELETE("/:id", handle(training.DeleteCourse))
		r.GET("/final-papers", handle(training.FinalPapers))
		r.PUT("/:id/category", handle(training.SetCourseCategory))
		r.PUT("/:id/draft", handle(training.SaveCourseDraft))
		r.DELETE("/:id/draft", handle(training.DiscardCourseDraft))
		r.GET("/:id/editable", handle(training.EditableCourse))
		r.PUT("/:id/listed", handle(training.SetCourseListed))
		r.POST("/:id/publish", handle(training.PublishCourse))
	})

	// 维护课程分类及其层级关系。
	api.Route("/course-categories", func(r *Router) {
		r.GET("", handle(training.CourseCategories))
		r.POST("", handle(training.CreateCourseCategory))
		r.PUT("/:id", handle(training.UpdateCourseCategory))
		r.DELETE("/:id", handle(training.DeleteCourseCategory))
		r.PUT("/:id/move", handle(training.MoveCourseCategory))
	})

	// 选择指派对象、预览范围、下发或撤销指派，并调整指派成员。
	api.Route("/course-assignments", func(r *Router) {
		r.GET("", handle(training.CourseAssignments))
		r.POST("", handle(training.AssignCourse))
		r.PUT("/:id", handle(training.UpdateAssignment))
		r.GET("/departments", handle(training.Departments))
		r.GET("/people", handle(training.ExamPeople))
		r.POST("/preview", handle(training.PreviewAssignment))
		r.GET("/:id/members", handle(training.AssignmentMembers))
		r.POST("/:id/members", handle(training.AssignCourse))
		r.POST("/:id/revoke", handle(training.RevokeAssignment))
		r.DELETE("/:id/members/:member", handle(training.RemoveAssignmentMember))
	})

	// 查询学员的课程学习记录和学习明细。
	api.Route("/course-enrollments", func(r *Router) {
		r.GET("", handle(training.CourseEnrollments))
		r.GET("/:id", handle(training.EnrollmentDetail))
	})

	// 上传课程文档、重试转换、查看原文件和转换后的 PDF。
	api.Route("/course-documents", func(r *Router) {
		r.POST("", handle(training.UploadCourseDocument))
		r.GET("/:id", handle(training.CourseDocument))
		r.GET("/:id/pdf", handle(training.CourseDocumentPDF))
		r.POST("/:id/retry", handle(training.RetryCourseDocument))
		r.GET("/:id/source", handle(training.CourseDocumentSource))
	})

	api.GET("/course-covers/:id", handle(training.CourseCover))
	api.GET("/course-lessons/:id/pdf", handle(training.CoursePDF))

	// 始终允许查询 SCORM 配置选项，配置播放器后才注册课件制作和包管理接口。
	api.GET("/scorm-options", handle(training.ScormOptions))
	if config.Scorm().PlayerOrigin != "" {
		registerCoursewareRoutes(api)
	}
}

// registerCoursewareRoutes 注册 AI 课件制作和 SCORM 包管理接口，沿用课程管理权限。
func registerCoursewareRoutes(api *Router) {
	// 管理 AI 课件生成任务，支持对话修改、预览、打包和取消。
	api.Route("/courseware", func(r *Router) {
		r.GET("", handle(training.CoursewareList))
		r.POST("", handle(training.GenerateCourseware))
		r.GET("/:id", handle(training.Courseware))
		r.DELETE("/:id", handle(training.Courseware))
		r.POST("/:id/cancel", handle(training.Courseware))
		r.POST("/:id/chat", handle(training.Courseware))
		r.POST("/:id/package", handle(training.Courseware))
		r.POST("/:id/preview", handle(training.Courseware))
		r.POST("/:id/rename", handle(training.Courseware))
	})

	// 上传 SCORM 包、查询处理结果、重试和预览。
	api.Route("/course-scorm-packages", func(r *Router) {
		r.POST("", handle(training.UploadScorm))
		r.GET("/:id", handle(training.ScormPackage))
		r.POST("/:id/preview", handle(training.LaunchScorm))
		r.POST("/:id/retry", handle(training.ScormPackage))
		r.GET("/:id/source", handle(training.ScormPackage))
	})
}

// registerQuestions 管理试题、知识点、题库导入和 AI 出题。
func registerQuestions(r *Router) {
	api := r.Require(constant.PermissionTrainingContent)

	api.Route("/questions", func(r *Router) {
		r.GET("", handle(training.Questions))
		r.POST("", handle(training.SaveQuestions))
		r.POST("/preview", handle(training.PreviewQuestion))
		r.GET("/:id/source", handle(training.QuestionSource))
	})

	// 维护知识点及其层级关系。
	api.Route("/knowledge-points", func(r *Router) {
		r.GET("", handle(training.KnowledgePoints))
		r.POST("", handle(training.CreateKnowledgePoint))
		r.PUT("/:id", handle(training.UpdateKnowledgePoint))
		r.DELETE("/:id", handle(training.DeleteKnowledgePoint))
		r.PUT("/:id/move", handle(training.MoveKnowledgePoint))
	})

	// 下载导入模板、提交题库导入任务和查看导入报告。
	api.Route("/question-imports", func(r *Router) {
		r.GET("", handle(training.Imports))
		r.POST("", handle(training.SubmitImport))
		r.GET("/template", handle(training.ImportTemplate))
		r.GET("/:id/report", handle(training.ImportReport))
	})

	// 创建 AI 出题任务，编辑、发布或取消生成的草稿。
	api.Route("/question-generations", func(r *Router) {
		r.GET("", handle(training.QuestionStudios))
		r.POST("", handle(training.QuestionStudios))
		r.GET("/:id", handle(training.QuestionStudio))
		r.POST("/:id/cancel", handle(training.QuestionStudio))
		r.POST("/:id/edit", handle(training.QuestionStudio))
		r.POST("/:id/publish", handle(training.QuestionStudio))
	})
}

// registerPapers 管理试卷、试卷分类和导入任务，与题库共用内容维护权限。
func registerPapers(r *Router) {
	api := r.Require(constant.PermissionTrainingContent)

	// 查询和保存试卷，查看试卷 PDF，单独或批量调整分类。
	api.Route("/papers", func(r *Router) {
		r.GET("", handle(training.Papers))
		r.POST("", handle(training.SavePaper))
		r.GET("/:id", handle(training.Paper))
		r.PUT("/category", handle(training.SetPaperCategories))
		r.PUT("/:id/category", handle(training.SetPaperCategory))
		r.GET("/:id/pdf", handle(training.PaperPDF))
	})

	api.Route("/paper-categories", func(r *Router) {
		r.GET("", handle(training.PaperCategories))
		r.POST("", handle(training.CreatePaperCategory))
		r.PUT("/:id", handle(training.UpdatePaperCategory))
		r.DELETE("/:id", handle(training.DeletePaperCategory))
	})

	// 核对导入原件和试题明细，修改草稿、发布或重试导入。
	api.Route("/paper-imports", func(r *Router) {
		r.GET("", handle(training.PaperImports))
		r.POST("", handle(training.SubmitPaperImport))
		r.GET("/:id", handle(training.PaperImport))
		r.PATCH("/:id/draft", handle(training.SavePaperImport))
		r.GET("/:id/items", handle(training.PaperImportItems))
		r.POST("/:id/publish", handle(training.PublishPaperImport))
		r.POST("/:id/retry", handle(training.RetryPaperImport))
		r.GET("/:id/source", handle(training.PaperImportSource))
	})
}

// registerPractices 管理练习的创建、编辑、邀请和参与名单。
func registerPractices(r *Router) {
	api := r.Require(constant.PermissionPracticeManage)

	api.Route("/practices", func(r *Router) {
		r.GET("", handle(training.Practices(false)))
		r.POST("", handle(training.SavePractice))
		r.GET("/:id", handle(training.Practice(false)))
		r.PUT("/:id", handle(training.SavePractice))
		r.POST("/:id/invite", handle(training.InvitePractice))
		r.GET("/:id/roster", handle(training.PracticeRoster))
	})

	// 配置练习所需的部门、人员和试题选项沿用练习管理权限。
	api.GET("/practice-departments", handle(training.Departments))
	api.GET("/practice-people", handle(training.PracticePeople))
	api.GET("/practice-questions", handle(training.Questions))
}

// registerExams 按考试管理、成绩查看、异常复核和阅卷职责划分接口。
func registerExams(r *Router) {
	// 查分和阅卷都需要读取考试记录、应考名单和答卷详情。
	records := r.Require(constant.PermissionExamResults, constant.PermissionExamGrade)
	records.GET("/exam-records", handle(training.ManagedExamRecords))
	records.Route("/exams/:id", func(r *Router) {
		r.GET("/roster", handle(training.ExamRoster))
		r.GET("/attempts/:attemptId", handle(training.ExamAttempt))
	})

	r.Route("/exams", func(r *Router) {
		// 考试列表供考试管理、查分和阅卷共用，创建和修改考试另行授权。
		r.Require(
			constant.PermissionExamManage,
			constant.PermissionExamResults,
			constant.PermissionExamGrade,
		).GET("", handle(training.Exams))

		manage := r.Require(constant.PermissionExamManage)
		manage.POST("", handle(training.SaveExam))
		manage.GET("/:id", handle(training.Exam))
		manage.PUT("/:id", handle(training.SaveExam))
		manage.PATCH("/:id/enabled", handle(training.SetExamEnabled))
		manage.POST("/audience-count", handle(training.ExamAudienceCount))
		manage.POST("/check-rules", handle(training.CheckExamRule))
		manage.GET("/people", handle(training.ExamPeople))
		manage.GET("/departments", handle(training.Departments))
		manage.GET("/knowledge-points", handle(training.KnowledgePoints))
		manage.GET("/papers", handle(training.ExamPaperOptions))
		manage.GET("/papers/:paperId", handle(training.ExamPaperOption))

		// 同一份答卷的异常记录查看、异常裁定和阅卷评分分别校验权限。
		r.Route("/:id/attempts/:attemptId", func(r *Router) {
			r.Require(constant.PermissionExamResults).
				GET("/integrity", handle(training.ExamIntegrity))
			r.Require(constant.PermissionExamIntegrity).
				POST("/integrity", handle(training.DecideExamIntegrity))
			r.Require(constant.PermissionExamGrade).PUT("/review", handle(training.SaveExamReview))
		})
	})
}

// registerCertificates 管理证书、发放规则、发放记录和导出。
func registerCertificates(r *Router) {
	api := r.Require(constant.PermissionCertificateManage)

	api.GET("/certificate-export", handle(training.ExportCertificates))
	// 维护证书和背景图，查询发放选项并手动发放证书。
	api.Route("/certificates", func(r *Router) {
		r.GET("", handle(training.Certificates))
		r.POST("", middleware.BodyLimit(3<<20), handle(training.SaveCertificate))
		r.DELETE("/:id", handle(training.DeleteCertificate))
		r.POST(
			"/background",
			middleware.BodyLimit(8<<10),
			handle(training.CertificateBackground),
		)
		r.GET("/options", handle(training.CertificateOptions))
		r.POST("/:id/award", middleware.BodyLimit(512<<10), handle(training.Award))
	})

	// 配置和维护自动发放规则。
	api.Route("/certificate-rules", func(r *Router) {
		r.GET("", handle(training.CertificateRules))
		r.POST("", handle(training.SaveCertificateRules))
		r.PUT("/:id", handle(training.SaveCertificateRules))
		r.DELETE("/:id", handle(training.DeleteCertificateRule))
	})

	// 查询发放记录，按记录撤销已发放的证书。
	api.Route("/certificate-issues", func(r *Router) {
		r.GET("", handle(training.CertificateIssues))
		r.POST("/:id/revoke", middleware.BodyLimit(512<<10), handle(training.RevokeCertificate))
	})
}
