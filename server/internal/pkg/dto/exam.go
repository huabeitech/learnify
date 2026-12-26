package dto

import (
	"time"

	"learnify/server/internal/pkg/enums"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

type ExamPhase string

const (
	ExamDraft     ExamPhase = "draft"
	ExamScheduled ExamPhase = "scheduled"
	ExamOpen      ExamPhase = "open"
	ExamClosed    ExamPhase = "closed"
	ExamClosing   ExamPhase = "closing" // List filter only.
)

type ExamAudience struct {
	Audience
	IncludeDescendants bool `json:"includeDescendants"`
}

type ExamRuleGroup struct {
	ID                 int                `json:"id"`
	QuestionKind       qkind.QuestionKind `json:"questionKind,omitempty"`
	KnowledgePointID   uint64             `json:"knowledgePointId,omitempty"`
	KnowledgePointName string             `json:"knowledgePointName,omitempty"`
	IncludeDescendants bool               `json:"includeDescendants"`
	QuestionCount      int                `json:"questionCount"`
	PointsPerQuestion  int                `json:"pointsPerQuestion"`
}

type ExamRuleConfig struct {
	PaperID        uint64          `json:"paperId,omitempty"`
	PaperVersionID uint64          `json:"paperVersionId,omitempty"`
	PaperVersionNo int             `json:"paperVersionNo,omitempty"`
	PaperTitle     string          `json:"paperTitle,omitempty"`
	Groups         []ExamRuleGroup `json:"groups,omitempty"`
}

type ExamRuleInput struct {
	AIGrading bool                `json:"aiGrading"`
	RuleType  *enums.ExamRuleType `json:"ruleType"`
	Config    ExamRuleConfig      `json:"config"`
}

type ExamInput struct {
	Integrity       ExamIntegrity `json:"integrity"`
	Title           string        `json:"title"`
	Description     string        `json:"description"`
	StartAt         *time.Time    `json:"startAt"`
	EndAt           *time.Time    `json:"endAt"`
	DurationSeconds *int          `json:"durationSeconds"`
	MaxAttempts     int           `json:"maxAttempts"`
	PassScore       *int          `json:"passScore"`
	Audience        ExamAudience  `json:"audience"`
	Rule            ExamRuleInput `json:"rule"`
	UpdatedAt       *time.Time    `json:"updatedAt"`
	Publish         bool          `json:"publish"`
}

type ExamCounts struct {
	Participants int64 `json:"participants"`
	Started      int64 `json:"started"`
	Submitted    int64 `json:"submitted"`
}

type ExamSummary struct {
	ID          string              `json:"id"`
	Title       string              `json:"title"`
	StartAt     *time.Time          `json:"startAt"`
	EndAt       *time.Time          `json:"endAt"`
	PublishedAt *time.Time          `json:"publishedAt"`
	UpdatedAt   time.Time           `json:"updatedAt"`
	Phase       ExamPhase           `json:"phase"`
	Enabled     bool                `json:"enabled"`
	RuleType    *enums.ExamRuleType `json:"ruleType"`
	Counts      *ExamCounts         `json:"counts"`
}

type ExamDetail struct {
	Integrity *ExamIntegrity `json:"integrity"`
	ExamSummary
	Description     string        `json:"description"`
	DurationSeconds *int          `json:"durationSeconds"`
	MaxAttempts     int           `json:"maxAttempts"`
	PassScore       *int          `json:"passScore"`
	TotalScore      *int          `json:"totalScore"`
	Audience        ExamAudience  `json:"audience"`
	Rule            ExamRuleInput `json:"rule"`
}

type ExamGroupCheck struct {
	ID         int `json:"id"`
	Candidates int `json:"candidates"`
	Matched    int `json:"matched"`
}

type ExamRuleCheck struct {
	EssayCount             int              `json:"essayCount"`
	UnscoredCount          int              `json:"unscoredCount"`
	ShuffleEligible        int              `json:"shuffleEligible"`
	UnkeyedObjectiveCount  int              `json:"unkeyedObjectiveCount"`
	UnkeyedObjectivePoints int              `json:"unkeyedObjectivePoints,omitempty"`
	QuestionCount          int              `json:"questionCount"`
	TotalScore             int              `json:"totalScore"`
	Matched                int              `json:"matched"`
	Groups                 []ExamGroupCheck `json:"groups"`
	Config                 ExamRuleConfig   `json:"config"`
}

type ExamAudienceMatch struct {
	AudienceID uint64                       `json:"audienceId"`
	Type       enums.ExamAudienceTargetType `json:"type"`
	TargetID   any                          `json:"targetId"`
	Name       string                       `json:"name"`
}

type ExamStandard struct {
	Text string    `json:"text"`
	By   string    `json:"by"`
	At   time.Time `json:"at"`
}
type ExamQuestionContent struct {
	Standard *ExamStandard `json:"standard,omitempty"`
	Rubric   string        `json:"rubric,omitempty"`

	AllowShuffle bool                     `json:"allowShuffle,omitempty"`
	AnswerKey    AnswerKey                `json:"answerKey"`
	GradingNotes questioncontent.Document `json:"gradingNotes,omitempty"`

	BlankIDs    []string                 `json:"blankIds,omitempty"`
	Kind        qkind.QuestionKind       `json:"kind"`
	Stem        questioncontent.Document `json:"stem"`
	Explanation questioncontent.Document `json:"explanation"`
	Options     []Choice                 `json:"options"`
}

type ExamRuleMatch struct {
	GroupID                  int      `json:"groupId"`
	MatchedKnowledgePointIDs []uint64 `json:"matchedKnowledgePointIds"`
}

type ExamPaperOption struct {
	Material
	VersionNo int `json:"versionNo"`
}

type ExamMember struct {
	UserID         string               `json:"userId"`
	Name           string               `json:"name"`
	DepartmentName *string              `json:"departmentName"`
	Status         string               `json:"status"`
	HighestScore   *int                 `json:"highestScore"`
	Passed         *bool                `json:"passed"`
	Attempts       []ExamAttemptSummary `json:"attempts"`
}

type GradingCounts struct {
	Done    int64 `json:"done"`
	Running int64 `json:"running"`
	Manual  int64 `json:"manual"`
}
type ExamRoster struct {
	Grading *GradingCounts `json:"grading,omitempty"`
	PageResult[ExamMember]
	ExamCounts
	Title      string    `json:"title"`
	Phase      ExamPhase `json:"phase"`
	TotalScore *int      `json:"totalScore"`
}

type ExamAttemptSummary struct {
	Graded          int64                   `json:"graded,omitempty"`
	GradingTotal    int64                   `json:"gradingTotal,omitempty"`
	GradingState    string                  `json:"gradingState,omitempty"`
	SavedCount      int64                   `json:"savedCount,omitempty"`
	IntegrityStatus string                  `json:"integrityStatus,omitempty"`
	LeaveCount      int                     `json:"leaveCount,omitempty"`
	PendingReview   bool                    `json:"pendingReview"`
	ID              string                  `json:"id"`
	AttemptNo       int                     `json:"attemptNo"`
	Status          enums.ExamAttemptStatus `json:"status"`
	StartedAt       time.Time               `json:"startedAt"`
	DeadlineAt      time.Time               `json:"deadlineAt"`
	SubmittedAt     *time.Time              `json:"submittedAt"`
	SubmitType      *enums.ExamSubmitType   `json:"submitType"`
	Score           *int                    `json:"score"`
	Passed          *bool                   `json:"passed"`
}

type ExamAttemptItem struct {
	GradingStage  string  `json:"gradingStage,omitempty"`
	Correct       *bool   `json:"correct,omitempty"`
	GradeSource   string  `json:"gradeSource,omitempty"`
	ReviewReason  string  `json:"reviewReason,omitempty"`
	Answer        *Answer `json:"answer"`
	ReviewComment string  `json:"reviewComment,omitempty"`

	ID       uint64              `json:"id"`
	Position int                 `json:"position"`
	Points   int                 `json:"points"`
	Content  ExamQuestionContent `json:"content"`

	AwardedPoints     *int   `json:"awardedPoints"`
	QuestionID        string `json:"questionId"`
	RuleGroupID       *int   `json:"ruleGroupId"`
	PaperItemPosition *int   `json:"paperItemPosition"`
}

type ExamAttemptDetail struct {
	ReviewRevision int        `json:"reviewRevision"`
	ReviewedBy     *string    `json:"reviewedBy,omitempty"`
	ReviewedAt     *time.Time `json:"reviewedAt,omitempty"`
	ExamAttemptSummary
	Title      string            `json:"title"`
	Name       string            `json:"name"`
	TotalScore int               `json:"totalScore"`
	Rule       ExamRuleInput     `json:"rule"`
	Items      []ExamAttemptItem `json:"items"`
}

type ExamAudiencePerson struct {
	PracticeAudiencePerson
	Username string `json:"username"`
}

type ExamReviewItem struct {
	Correct       *bool  `json:"correct,omitempty"`
	ID            uint64 `json:"id"`
	AwardedPoints *int   `json:"awardedPoints"`
	ReviewComment string `json:"reviewComment"`
}

type ExamReviewInput struct {
	StandardItemID uint64           `json:"standardItemId,omitempty"`
	Standard       string           `json:"standard,omitempty"`
	Revision       int              `json:"revision"`
	Complete       bool             `json:"complete"`
	Items          []ExamReviewItem `json:"items"`
}

type ExamRecordFilter struct {
	Source                                 string
	TraceCode, IntegrityStatus, SubmitType string
	ShowIntegrity                          bool
	PendingReview                          *bool
	Learner                                string
	Title                                  string
	Status                                 enums.ExamAttemptStatus
	Passed                                 *bool
	From, Until                            time.Time
}

type ManagedExamRecord struct {
	CourseID    *uint64 `json:"courseId,omitempty"`
	Integrity   *string `json:"-"`
	Switching   bool    `json:"switching,omitempty"`
	TraceCode   *string `json:"traceCode,omitempty"`
	LeaveMillis int64   `json:"leaveMillis,omitempty"`
	ExamAttemptSummary
	ExamID         string  `json:"examId"`
	Title          string  `json:"title"`
	Name           string  `json:"name"`
	DepartmentName *string `json:"departmentName"`
}
