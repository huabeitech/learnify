package enums

// QuestionKind defines the supported question types.
type QuestionKind string

const (
	QuestionKindSingleChoice   QuestionKind = "single_choice"
	QuestionKindMultipleChoice QuestionKind = "multiple_choice"
	QuestionKindTrueFalse      QuestionKind = "true_false"
	QuestionKindFillBlank      QuestionKind = "fill_blank"
	QuestionKindEssay          QuestionKind = "essay"
)

var QuestionKindValues = []QuestionKind{
	QuestionKindSingleChoice,
	QuestionKindMultipleChoice,
	QuestionKindTrueFalse,
	QuestionKindFillBlank,
	QuestionKindEssay,
}

var questionKindLabelMap = map[QuestionKind]string{
	QuestionKindSingleChoice:   "单选",
	QuestionKindMultipleChoice: "多选",
	QuestionKindTrueFalse:      "判断",
	QuestionKindFillBlank:      "填空",
	QuestionKindEssay:          "问答",
}

func GetQuestionKindLabel(value QuestionKind) string { return questionKindLabelMap[value] }

func IsValidQuestionKind(value string) bool {
	for _, item := range QuestionKindValues {
		if string(item) == value {
			return true
		}
	}
	return false
}
