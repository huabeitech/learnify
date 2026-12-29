package enums

type LessonKind string

const (
	LessonKindText  LessonKind = "text"
	LessonKindPDF   LessonKind = "pdf"
	LessonKindScorm LessonKind = "scorm"
)

var lessonKindLabelMap = map[LessonKind]string{
	LessonKindText:  "图文",
	LessonKindPDF:   "PDF",
	LessonKindScorm: "SCORM",
}

type ScormPackageStatus string

const (
	ScormPackageStatusPending    ScormPackageStatus = "pending"
	ScormPackageStatusProcessing ScormPackageStatus = "processing"
	ScormPackageStatusReady      ScormPackageStatus = "ready"
	ScormPackageStatusFailed     ScormPackageStatus = "failed"
)

var scormPackageStatusLabelMap = map[ScormPackageStatus]string{
	ScormPackageStatusPending:    "等待处理",
	ScormPackageStatusProcessing: "处理中",
	ScormPackageStatusReady:      "就绪",
	ScormPackageStatusFailed:     "失败",
}

type ScormCompletion string

const (
	ScormCompletionIncomplete ScormCompletion = "incomplete"
	ScormCompletionCompleted  ScormCompletion = "completed"
)

var scormCompletionLabelMap = map[ScormCompletion]string{
	ScormCompletionIncomplete: "未完成",
	ScormCompletionCompleted:  "已完成",
}

type ScormSuccess string

const (
	ScormSuccessUnknown ScormSuccess = "unknown"
	ScormSuccessPassed  ScormSuccess = "passed"
	ScormSuccessFailed  ScormSuccess = "failed"
)

var scormSuccessLabelMap = map[ScormSuccess]string{
	ScormSuccessUnknown: "未知",
	ScormSuccessPassed:  "通过",
	ScormSuccessFailed:  "未通过",
}
