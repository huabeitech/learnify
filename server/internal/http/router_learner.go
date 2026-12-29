package http

import (
	"learnify/server/internal/config"
	"learnify/server/internal/http/handler/training"
	"learnify/server/internal/http/middleware"
)

// registerLearnerRoutes 注册学员首页、学习概览、证书和课程、考试、练习入口。
func registerLearnerRoutes(verified *Router) {
	learning := verified.With(middleware.RequireLearnerAccess)
	learning.GET("/my-certificates", handle(training.MyCertificates))
	learning.GET("/certificate-check/:token", handle(training.VerifyCertificate))

	learning.GET("/learner-home/schedule", handle(training.HomeSchedule))
	learning.GET("/learning-overview", handle(training.LearningOverview))
	learning.GET("/learner-home/courses", handle(training.HomeCourses))

	learning.Route("/courses", registerLearningCourses)
	registerLearnerExams(learning, verified)
	registerLearnerPractices(learning)
}

// registerLearningCourses 处理课程浏览、加入课程、章节学习和进度保存。
func registerLearningCourses(courses *Router) {
	courses.GET("/categories", handle(training.LearningCategories))
	courses.GET("", handle(training.LearningList))
	// 课程库和我的课程共用详情、浏览记录和封面接口，按入口区分访问范围。
	for _, scope := range []string{"library", "learning"} {
		courses.Route("/"+scope+"/:id", func(r *Router) {
			r.GET("", handle(training.LearningDetail(scope)))
			r.POST("/views", handle(training.RecordCourseView(scope)))
			r.GET("/cover", handle(training.LearningCover(scope)))
		})
	}
	courses.POST("/library/:id/join", handle(training.JoinCourse))

	// 章节操作仅挂在已加入课程的学习路径下。
	courses.Route("/learning/:id/chapters/:chapter", func(r *Router) {
		r.POST("/study", handle(training.StudyChapter))
		r.POST("/open", handle(training.OpenChapter))
		r.PUT("/position", handle(training.SaveReadingPosition))
		r.GET("/pdf", handle(training.LearningPDF))

		// 配置播放器后才开放 SCORM 课件启动和进度回传。
		if config.Scorm().PlayerOrigin != "" {
			r.POST("/scorm/launch", handle(training.LaunchScorm))
			r.PUT("/scorm/progress", middleware.BodyLimit(3<<20), handle(training.SaveScorm))
		}
	})
}

// registerLearnerExams 处理考试列表、考试记录、开考、答题和交卷。
func registerLearnerExams(learning, verified *Router) {
	learning.GET("/exam-records", handle(training.ExamRecords))
	learning.Route("/exams", func(r *Router) {
		r.GET("", handle(training.LearnerExams))
		r.GET("/:id", handle(training.LearnerExam))
		r.POST("/:id/start", handle(training.StartLearnerExam))
	})

	// 已开始的考试按原截止时间继续作答，结果查询也保留原有豁免。
	verified.Route("/exams/:id/attempts/:attemptId", func(r *Router) {
		r.GET("/blank-results", handle(training.LearnerExamResults(true)))
		r.GET("/results", handle(training.LearnerExamResults(false)))
		r.POST("/window", handle(training.SyncExamWindow))
		r.PUT("/current-question", handle(training.SaveLearnerExamCurrentQuestion))
		r.PUT("/answers/:itemId", handle(training.SaveLearnerExamAnswer))
		r.POST("/submit", handle(training.SubmitLearnerExam))
	})
}

// registerLearnerPractices 处理练习列表、练习记录、分轮作答和复习。
func registerLearnerPractices(learning *Router) {
	learning.GET("/practice-records", handle(training.PracticeRecords))
	learning.Route("/practices", func(r *Router) {
		r.GET("", handle(training.Practices(true)))
		r.GET("/:id", handle(training.Practice(true)))
		r.GET("/:id/study", handle(training.StudyPractice))
		r.POST("/:id/start", handle(training.StartPractice))
		r.POST("/:id/answers", handle(training.SubmitPractice))
		r.POST("/:id/rounds", handle(training.RestartPractice))
	})

	// 复习流程单独管理复习会话、题目操作和答案提交。
	learning.Route("/practice-reviews", func(r *Router) {
		r.GET("", handle(training.Reviews(false)))
		r.GET("/session", handle(training.Reviews(true)))
		r.GET("/:item", handle(training.ReviewDetail))
		r.PUT("/:item/:action", handle(training.UpdateReview))
		r.POST("/answers", handle(training.SubmitReview))
	})
}
