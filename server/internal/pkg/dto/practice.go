package dto

import "time"

type Audience struct {
	Users       []string `json:"users"`
	Departments []uint64 `json:"departments"`
	All         bool     `json:"all"`
}

type PracticeInput struct {
	AllowStudy  *bool      `json:"allowStudy"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DeadlineAt  *time.Time `json:"deadlineAt"`
	UpdatedAt   *time.Time `json:"updatedAt"`
	QuestionIDs []string   `json:"questionIds"`
	Audience    Audience   `json:"audience"`
	Publish     bool       `json:"publish"`
}

type PracticeSummary struct {
	AllowStudy  bool       `json:"allowStudy"`
	ID          uint64     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DeadlineAt  *time.Time `json:"deadlineAt"`
	PublishedAt *time.Time `json:"publishedAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	Count       int64      `json:"count"`
	Answered    int64      `json:"answered"`
	Correct     int64      `json:"correct"`
	Started     bool       `json:"started"`
	Completed   bool       `json:"completed"`
	CanAnswer   bool       `json:"canAnswer"`
}

type PracticeRoundRequest struct {
	Round int `json:"round"`
}

type PracticeDetail struct {
	PracticeSummary
	Round    int                `json:"round"`
	Audience *Audience          `json:"audience,omitempty"`
	Items    []PracticeQuestion `json:"items"`
}

type PracticeQuestion struct {
	Favorite bool   `json:"favorite,omitempty"`
	ItemID   uint64 `json:"itemId"`
	Question
	First  *PracticeResult `json:"first,omitempty"`
	Latest *PracticeResult `json:"latest,omitempty"`
}

type PracticeResult struct {
	Answer *Answer `json:"answer"`

	AttemptNo int `json:"attemptNo"`

	Correct *bool `json:"correct,omitempty"`
}

type PracticeSubmission struct {
	Answer *Answer `json:"answer"`

	Round     int    `json:"round"`
	ItemID    uint64 `json:"itemId"`
	AttemptNo int    `json:"attemptNo"`
}

type PracticePerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PracticeAudiencePerson struct {
	PracticePerson
	DepartmentID *uint64 `json:"departmentId"`
}

type PracticeMember struct {
	ObjectiveCount int64 `json:"objectiveCount"`
	PracticePerson
	Eligible    bool       `json:"eligible"`
	StartedAt   *time.Time `json:"startedAt"`
	CompletedAt *time.Time `json:"completedAt"`
	Answered    int64      `json:"answered"`
	Correct     int64      `json:"correct"`
}

type PracticeRoster struct {
	PageResult[PracticeMember]
	Eligible   int64 `json:"eligible"`
	NotStarted int64 `json:"notStarted"`
	InProgress int64 `json:"inProgress"`
	Completed  int64 `json:"completed"`
}

type PracticeRecordStatus string

const (
	PracticeRecordActive    PracticeRecordStatus = "active"
	PracticeRecordCompleted PracticeRecordStatus = "completed"
	PracticeRecordStopped   PracticeRecordStatus = "stopped"
)

type PracticeRecord struct {
	Graded         int64      `json:"graded"` // 本轮首次作答中有对错判定的题数
	StartedAt      time.Time  `json:"startedAt"`
	ID             uint64     `json:"id"`
	Title          string     `json:"title"`
	Round          int        `json:"round"`
	LastAnsweredAt *time.Time `json:"lastAnsweredAt"`
	Count          int64      `json:"count"`
	Answered       int64      `json:"answered"`
	Correct        int64      `json:"correct"`
	Completed      bool       `json:"completed"`
	Expired        bool       `json:"expired"`
	CanAnswer      bool       `json:"canAnswer"`
}
