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
