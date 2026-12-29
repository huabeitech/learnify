package http

import (
	"learnify/server/internal/config"
	"learnify/server/internal/http/handler/training"
	"learnify/server/internal/http/middleware"

	"github.com/gin-gonic/gin"
)

// registerLearnerRoutes 注册学员首页、学习概览、证书和课程、考试、练习入口。
func registerLearnerRoutes(verified *gin.RouterGroup) {
	learning := verified.Group("", middleware.RequireLearnerAccess)
	learning.GET("/my-certificates", handle(training.MyCertificates))
	learning.GET("/certificate-check/:token", handle(training.VerifyCertificate))

	learning.GET("/learner-home/schedule", handle(training.HomeSchedule))
	learning.GET("/learning-overview", handle(training.LearningOverview))
	learning.GET("/learner-home/courses", handle(training.HomeCourses))

	registerLearningCourses(learning.Group("/courses"))
	registerLearnerExams(learning, verified)
	registerLearnerPractices(learning)
}

// registerLearningCourses 处理课程浏览、加入课程、章节学习和进度保存。
func registerLearningCourses(courses *gin.RouterGroup) {
	courses.GET("/categories", handle(training.LearningCategories))
	courses.GET("", handle(training.LearningList))
	// 课程库和我的课程共用详情、浏览记录和封面接口，按入口区分访问范围。
	for _, scope := range []string{"library", "learning"} {
		courses.GET("/"+scope+"/:id", handle(training.LearningDetail(scope)))
		courses.POST("/"+scope+"/:id/views", handle(training.RecordCourseView(scope)))
		courses.GET("/"+scope+"/:id/cover", handle(training.LearningCover(scope)))
	}
	courses.POST("/library/:id/join", handle(training.JoinCourse))

	// 章节操作仅挂在已加入课程的学习路径下。
	chapters := courses.Group("/learning/:id/chapters/:chapter")
	chapters.POST("/study", handle(training.StudyChapter))
	chapters.POST("/open", handle(training.OpenChapter))
	chapters.PUT("/position", handle(training.SaveReadingPosition))
	chapters.GET("/pdf", handle(training.LearningPDF))

	// 配置播放器后才开放 SCORM 课件启动和进度回传。
	if config.Scorm().PlayerOrigin != "" {
		chapters.POST("/scorm/launch", handle(training.LaunchScorm))
		chapters.PUT("/scorm/progress", middleware.BodyLimit(3<<20), handle(training.SaveScorm))
	}
}

// registerLearnerExams 处理考试列表、考试记录、开考、答题和交卷。
func registerLearnerExams(learning, verified *gin.RouterGroup) {
	learning.GET("/exam-records", handle(training.ExamRecords))
	exams := learning.Group("/exams")
	exams.GET("", handle(training.LearnerExams))
	exams.GET("/:id", handle(training.LearnerExam))
	exams.POST("/:id/start", handle(training.StartLearnerExam))

	// 已开始的考试按原截止时间继续作答，结果查询也保留原有豁免。
	attempts := verified.Group("/exams/:id/attempts/:attemptId")
	attempts.GET("/blank-results", handle(training.LearnerExamResults(true)))
	attempts.GET("/results", handle(training.LearnerExamResults(false)))
	attempts.POST("/window", handle(training.SyncExamWindow))
	attempts.PUT("/current-question", handle(training.SaveLearnerExamCurrentQuestion))
	attempts.PUT("/answers/:itemId", handle(training.SaveLearnerExamAnswer))
	attempts.POST("/submit", handle(training.SubmitLearnerExam))
}

// registerLearnerPractices 处理练习列表、练习记录、分轮作答和复习。
func registerLearnerPractices(learning *gin.RouterGroup) {
	learning.GET("/practice-records", handle(training.PracticeRecords))
	practices := learning.Group("/practices")
	practices.GET("", handle(training.Practices(true)))
	practices.GET("/:id", handle(training.Practice(true)))
	practices.GET("/:id/study", handle(training.StudyPractice))
	practices.POST("/:id/start", handle(training.StartPractice))
	practices.POST("/:id/answers", handle(training.SubmitPractice))
	practices.POST("/:id/rounds", handle(training.RestartPractice))

	// 复习流程单独管理复习会话、题目操作和答案提交。
	reviews := learning.Group("/practice-reviews")
	reviews.GET("", handle(training.Reviews(false)))
	reviews.GET("/session", handle(training.Reviews(true)))
	reviews.GET("/:item", handle(training.ReviewDetail))
	reviews.PUT("/:item/:action", handle(training.UpdateReview))
	reviews.POST("/answers", handle(training.SubmitReview))
}
