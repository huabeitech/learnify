package enums

type LessonKind string

const (
	LessonKindText LessonKind = "text"
	LessonKindPDF  LessonKind = "pdf"
)

var lessonKindLabelMap = map[LessonKind]string{
	LessonKindText: "图文",
	LessonKindPDF:  "PDF",
}
