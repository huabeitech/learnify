package dto

import (
	"time"

	"learnify/shared/question/answers"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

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
