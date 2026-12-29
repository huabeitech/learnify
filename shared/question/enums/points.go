package enums

type QuestionPoints int

const (
	QuestionPointsMax QuestionPoints = 100000
)

var questionPointsLabelMap = map[QuestionPoints]string{
	QuestionPointsMax: "单题分值上限",
}
