package dto

import (
	"time"

	"learnify/shared/question/answers"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

type NamedItem struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type Department struct {
	NamedItem
	ParentID uint64 `json:"parentId"`
	Members  int64  `json:"members"`
}

type DepartmentOverview struct {
	Departments  []Department `json:"departments"`
	TotalMembers int64        `json:"totalMembers"`
}

type KnowledgePointInput struct {
	UpdatedAt   time.Time `json:"updatedAt"`
	ParentID    *uint64   `json:"parentId"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	SortOrder   *int32    `json:"sortOrder"`
}

type TreeMove struct {
	TargetID  uint64 `json:"targetId"`
	Placement string `json:"placement"`
}

type KnowledgePoint struct {
	ID          uint64    `json:"id"`
	ParentID    *uint64   `json:"parentId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SortOrder   int32     `json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
	CreatedBy   string    `json:"createdBy"`
	UpdatedAt   time.Time `json:"updatedAt"`
	UpdatedBy   string    `json:"updatedBy"`
}

type Choice struct {
	ID      uint64                   `json:"id"`
	Content questioncontent.Document `json:"content"`
	// ClientID identifies a new option within one authoring request.
	ClientID uint64 `json:"clientId,omitempty"`
}

type BlankSetting = answers.BlankSetting
type BlankSettings = answers.BlankSettings
type AnswerKey = answers.Key
type Answer = answers.Response

type Question struct {
	AllowShuffle bool                     `json:"allowShuffle"`
	AnswerKey    AnswerKey                `json:"answerKey,omitzero"`
	GradingNotes questioncontent.Document `json:"gradingNotes,omitempty"`
	BlankIDs     []string                 `json:"blankIds,omitempty"`
	ID           string                   `json:"id"`
	UpdatedAt    time.Time                `json:"updatedAt"`
	Kind         qkind.QuestionKind       `json:"kind"`
	Stem         questioncontent.Document `json:"stem"`
	Explanation  questioncontent.Document `json:"explanation,omitempty"`

	Options           []Choice `json:"options"`
	KnowledgePointIDs []uint64 `json:"knowledgePointIds"`
}

type PaperCategory struct {
	NamedItem
	Count int64 `json:"count"`
}

type PaperCategoryOverview struct {
	Categories    []PaperCategory `json:"categories"`
	Total         int64           `json:"total"`
	Uncategorized int64           `json:"uncategorized"`
}

type Material struct {
	NamedItem
	CategoryID *uint64        `json:"categoryId,omitempty"`
	VersionID  uint64         `json:"versionId"`
	Items      []MaterialItem `json:"items"`
}

type MaterialItem struct {
	DefaultPoints bool                     `json:"defaultPoints,omitempty"`
	AnswerKey     AnswerKey                `json:"answerKey,omitzero"`
	BlankIDs      []string                 `json:"blankIds,omitempty"`
	QuestionID    string                   `json:"questionId"`
	Title         questioncontent.Document `json:"title"`
	Points        int                      `json:"points"`
	Kind          qkind.QuestionKind       `json:"kind,omitempty"`
	Options       []Choice                 `json:"options,omitempty"`
}
