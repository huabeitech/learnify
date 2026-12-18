package model

import (
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/pkg/enums"
	"learnify/shared/question/answers"
)

type Exam struct {
	AIGrading       bool    `gorm:"not null;default:false"`
	GradingCalls    int     `gorm:"not null;default:0"`
	Integrity       *string `gorm:"type:jsonb"`
	ID              string  `gorm:"type:uuid;primaryKey"`
	OrganizationID  uint64  `gorm:"not null;index:idx_exam_org_published"`
	Title           string  `gorm:"not null"`
	Description     string  `gorm:"not null"`
	StartAt         *time.Time
	EndAt           *time.Time
	DurationSeconds *int       `gorm:"type:integer"`
	MaxAttempts     int        `gorm:"type:integer;not null;default:1"`
	PassScore       *int       `gorm:"type:integer"`
	TotalScore      *int       `gorm:"type:integer"`
	PublishedAt     *time.Time `gorm:"index:idx_exam_org_published"`
	PublishedBy     *string    `gorm:"type:uuid"`
	// A nil value lets GORM apply the default while preserving an explicit false.
	Enabled   *bool     `gorm:"not null;default:true"`
	CreatedBy string    `gorm:"type:uuid;not null"`
	UpdatedBy string    `gorm:"type:uuid;not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

type ExamAudience struct {
	ID                 uint64                       `gorm:"primaryKey"`
	OrganizationID     uint64                       `gorm:"not null"`
	ExamID             string                       `gorm:"type:uuid;not null;index;uniqueIndex:uk_exam_audience_all,where:target_type = 'all';uniqueIndex:uk_exam_audience_user,where:target_type = 'user';uniqueIndex:uk_exam_audience_department,where:target_type = 'department'"`
	TargetType         enums.ExamAudienceTargetType `gorm:"not null;check:ck_exam_audience_target,(target_type = 'all' AND user_id IS NULL AND department_id IS NULL AND NOT include_descendants) OR (target_type = 'user' AND user_id IS NOT NULL AND department_id IS NULL AND NOT include_descendants) OR (target_type = 'department' AND user_id IS NULL AND department_id IS NOT NULL)"`
	UserID             *string                      `gorm:"type:uuid;uniqueIndex:uk_exam_audience_user"`
	DepartmentID       *uint64                      `gorm:"uniqueIndex:uk_exam_audience_department"`
	IncludeDescendants bool                         `gorm:"not null"`
}

type ExamParticipant struct {
	ID               uint64 `gorm:"primaryKey"`
	OrganizationID   uint64 `gorm:"not null;index:idx_exam_participant_user,priority:1"`
	ExamID           string `gorm:"type:uuid;not null;uniqueIndex:uk_exam_participant;index:idx_exam_participant_user,priority:3"`
	UserID           string `gorm:"type:uuid;not null;uniqueIndex:uk_exam_participant;index:idx_exam_participant_user,priority:2"`
	DisplayName      string `gorm:"not null"`
	DepartmentID     *uint64
	DepartmentName   *string
	MatchedAudiences string `gorm:"type:jsonb;not null"`
}

type ExamRule struct {
	ID             uint64              `gorm:"primaryKey"`
	OrganizationID uint64              `gorm:"not null"`
	ExamID         string              `gorm:"type:uuid;not null;uniqueIndex"`
	RuleType       *enums.ExamRuleType `gorm:"check:ck_exam_rule_type,rule_type = 'fixed_paper' OR rule_type = 'random_rules'"`
	Config         string              `gorm:"type:jsonb;not null;default:'{}'"`
	CreatedAt      time.Time           `gorm:"not null"`
	UpdatedAt      time.Time           `gorm:"not null"`
}

type ExamSourceQuestion struct {
	ID                uint64    `gorm:"primaryKey"`
	OrganizationID    uint64    `gorm:"not null"`
	ExamID            string    `gorm:"type:uuid;not null;uniqueIndex:uk_exam_source_question"`
	QuestionID        string    `gorm:"type:uuid;not null;uniqueIndex:uk_exam_source_question"`
	QuestionUpdatedAt time.Time `gorm:"not null"`
	KnowledgePoints   string    `gorm:"type:jsonb;not null"`
	QuestionContent   string    `gorm:"type:jsonb;not null"`
	RuleMatches       string    `gorm:"type:jsonb;not null;default:'[]'"`
	PaperItemID       *uint64
	PaperItemPosition *int `gorm:"type:integer"`
	PaperItemPoints   *int `gorm:"type:integer"`
}

type ExamPaper struct {
	ID             string    `gorm:"type:uuid;primaryKey"`
	OrganizationID uint64    `gorm:"not null"`
	ExamID         string    `gorm:"type:uuid;not null"`
	UserID         string    `gorm:"type:uuid;not null"`
	GeneratedAt    time.Time `gorm:"not null"`
	QuestionCount  int       `gorm:"type:integer;not null"`
	TotalScore     int       `gorm:"type:integer;not null"`
}

type ExamPaperItem struct {
	Correct          *bool
	GradeSource      string            `gorm:"not null;default:''"`
	ReviewReason     string            `gorm:"not null;default:''"`
	ID               uint64            `gorm:"primaryKey"`
	OrganizationID   uint64            `gorm:"not null"`
	ExamPaperID      string            `gorm:"type:uuid;not null;uniqueIndex:uk_exam_paper_item_position;uniqueIndex:uk_exam_paper_item_source"`
	SourceQuestionID uint64            `gorm:"not null;uniqueIndex:uk_exam_paper_item_source"`
	ExamRuleID       uint64            `gorm:"not null"`
	RuleGroupID      *int              `gorm:"type:integer"`
	Position         int               `gorm:"type:integer;not null;uniqueIndex:uk_exam_paper_item_position"`
	Points           int               `gorm:"type:integer;not null"`
	QuestionContent  string            `gorm:"type:jsonb;not null"`
	Answer           *answers.Response `gorm:"serializer:json;type:jsonb"`
	ReviewComment    string            `gorm:"not null;default:''"`
	AnswerRevision   int               `gorm:"type:integer;not null;default:0"`
	AnswerSavedAt    *time.Time
	AwardedPoints    *int `gorm:"type:integer"`
}

type ExamAttempt struct {
	GradingState      string     `gorm:"not null;default:'';index:idx_exam_grading,priority:1"`
	GradingNextAt     *time.Time `gorm:"index:idx_exam_grading,priority:2"`
	WindowKey         string     `gorm:"not null;default:''"`
	WindowVersion     int        `gorm:"not null;default:0"`
	TraceCode         *string    `gorm:"uniqueIndex"`
	LeaveCount        int        `gorm:"not null;default:0"`
	LeaveMillis       int64      `gorm:"not null;default:0"`
	LongestMillis     int64      `gorm:"not null;default:0"`
	IntegrityStatus   string     `gorm:"not null;default:''"`
	IntegrityRevision int        `gorm:"not null;default:0"`
	EventsCleared     bool       `gorm:"not null;default:false"`

	ID                 string `gorm:"type:uuid;primaryKey"`
	OrganizationID     uint64 `gorm:"not null"`
	ExamID             string `gorm:"type:uuid;not null;uniqueIndex:uk_exam_attempt_no;uniqueIndex:uk_exam_attempt_in_progress,where:status = 'in_progress'"`
	UserID             string `gorm:"type:uuid;not null;uniqueIndex:uk_exam_attempt_no;uniqueIndex:uk_exam_attempt_in_progress,where:status = 'in_progress'"`
	ExamPaperID        string `gorm:"type:uuid;not null;uniqueIndex"`
	CurrentPaperItemID *uint64
	AttemptNo          int                     `gorm:"type:integer;not null;uniqueIndex:uk_exam_attempt_no"`
	Status             enums.ExamAttemptStatus `gorm:"not null;default:in_progress;check:ck_exam_attempt_status,status = 'in_progress' OR status = 'submitted'"`
	StartedAt          time.Time               `gorm:"not null"`
	DeadlineAt         time.Time               `gorm:"not null;index:idx_exam_attempt_deadline,where:status = 'in_progress'"`
	SubmittedAt        *time.Time
	SubmitType         *enums.ExamSubmitType `gorm:"check:ck_exam_attempt_submit_method,submit_type = 'manual' OR submit_type = 'timeout' OR submit_type = 'forced'"`
	Score              *int                  `gorm:"type:integer"`
	Passed             *bool
	ReviewRevision     int     `gorm:"type:integer;not null;default:0"`
	ReviewedBy         *string `gorm:"type:uuid"`
	ReviewedAt         *time.Time
}

func (e *Exam) BeforeCreate(_ *gorm.DB) error {
	if e.UpdatedBy == "" {
		e.UpdatedBy = e.CreatedBy
	}
	return assignUUIDv7(&e.ID)
}

func (p *ExamPaper) BeforeCreate(_ *gorm.DB) error   { return assignUUIDv7(&p.ID) }
func (a *ExamAttempt) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&a.ID) }
