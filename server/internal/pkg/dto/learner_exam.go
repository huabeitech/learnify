package dto

import (
	"time"

	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

type LearnerExam struct {
	CourseID        *uint64    `json:"courseId,omitempty"`
	ID              string     `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Phase           ExamPhase  `json:"phase"`
	StartAt         *time.Time `json:"startAt"`
	EndAt           *time.Time `json:"endAt"`
	DurationSeconds *int       `json:"durationSeconds"`
	TotalScore      *int       `json:"totalScore"`
	PassScore       *int       `json:"passScore"`
	MaxAttempts     int        `json:"maxAttempts"`
}

type LearnerExamDetail struct {
	Integrity *ExamIntegrity `json:"integrity"`
	LearnerExam
	Attempts    []ExamAttemptSummary `json:"attempts"`
	NextAttempt int                  `json:"nextAttempt"`
	Active      *LearnerExamPaper    `json:"active"`
}

type LearnerExamPaper struct {
	Watermark          string            `json:"watermark,omitempty"`
	ID                 string            `json:"id"`
	AttemptNo          int               `json:"attemptNo"`
	DeadlineAt         time.Time         `json:"deadlineAt"`
	ServerNow          time.Time         `json:"serverNow"`
	CurrentPaperItemID *uint64           `json:"currentPaperItemId"`
	Items              []LearnerExamItem `json:"items"`
}

type LearnerExamCurrentQuestion struct {
	CurrentPaperItemID uint64 `json:"currentPaperItemId"`
}

type LearnerExamItem struct {
	BlankIDs []string                 `json:"blankIds,omitempty"`
	ID       uint64                   `json:"id"`
	Kind     qkind.QuestionKind       `json:"kind"`
	Stem     questioncontent.Document `json:"stem"`
	Options  []LearnerExamChoice      `json:"options"`
	Points   int                      `json:"points"`
	LearnerExamAnswer
}

type LearnerExamChoice struct {
	ID      uint64                   `json:"id"`
	Content questioncontent.Document `json:"content"`
}

type LearnerExamAnswer struct {
	Answer *Answer `json:"answer"`

	Revision int `json:"revision"`
}

type LearnerExamStart struct {
	AttemptNo int `json:"attemptNo"`
}

type LearnerExamRecord struct {
	CourseID *uint64 `json:"courseId,omitempty"`
	ExamAttemptSummary
	ExamID             string     `json:"examId"`
	Title              string     `json:"title"`
	TotalScore         *int       `json:"totalScore"`
	AwaitingAutoSubmit bool       `json:"awaitingAutoSubmit"`
	EndAt              *time.Time `json:"-"`
}

type GradedQuestion struct {
	BlankIDs      []string                 `json:"blankIds,omitempty"`
	Position      int                      `json:"position"`
	Stem          questioncontent.Document `json:"stem"`
	Points        int                      `json:"points,omitempty"`
	AwardedPoints *int                     `json:"awardedPoints,omitempty"`
	Correct       *bool                    `json:"correct"`
	ReviewComment string                   `json:"reviewComment"`
	Answer        *Answer                  `json:"answer"`
	Options       []Choice                 `json:"options,omitempty"`
}
type LearnerExamResults struct {
	Graded []GradedQuestion     `json:"graded,omitempty"`
	Blanks []LearnerBlankResult `json:"blanks"`
	Essays []LearnerEssayResult `json:"essays"`
}

type LearnerEssayResult struct {
	Position      int                      `json:"position"`
	Points        int                      `json:"points"`
	AwardedPoints int                      `json:"awardedPoints"`
	Stem          questioncontent.Document `json:"stem"`
	Answer        *Answer                  `json:"answer"`
	ReviewComment string                   `json:"reviewComment"`
}

type LearnerBlankResult struct {
	Answer        *Answer                  `json:"answer"`
	Position      int                      `json:"position"`
	Points        int                      `json:"points"`
	AwardedPoints int                      `json:"awardedPoints"`
	Stem          questioncontent.Document `json:"stem"`
	BlankIDs      []string                 `json:"blankIds"`
	AnswerKey     AnswerKey                `json:"answerKey"`
}
