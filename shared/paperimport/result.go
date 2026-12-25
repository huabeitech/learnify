package paperimport

import (
	"learnify/shared/agentapi"
	"learnify/shared/question/answers"
	questioncontent "learnify/shared/question/content"
	"learnify/shared/question/enums"
)

type Choice struct {
	ID      uint64                   `json:"id"`
	Content questioncontent.Document `json:"content"`
}

type BlankSetting = answers.BlankSetting
type BlankSettings = answers.BlankSettings
type AnswerKey = answers.Key

type Question struct {
	AnswerKey    AnswerKey                `json:"answerKey,omitzero"`
	GradingNotes questioncontent.Document `json:"gradingNotes,omitempty"`
	BlankIDs     []string                 `json:"blankIds,omitempty"`
	Kind         enums.QuestionKind       `json:"kind"`
	Stem         questioncontent.Document `json:"stem"`
	Explanation  questioncontent.Document `json:"explanation,omitempty"`

	Options []Choice `json:"options"`
}

type PaperSourceBlock = agentapi.SourceBlock
type PaperMaterial = agentapi.Material
type PaperImportProgress = agentapi.DocumentProgress

type PaperImportItem struct {
	Key                string   `json:"key"`
	Label              string   `json:"label"`
	Sources            []int    `json:"sources"`
	ExplanationSources []int    `json:"explanationSources,omitempty"`
	GradingSources     []int    `json:"gradingSources,omitempty"`
	AnswerSources      []int    `json:"answerSources"`
	Question           Question `json:"question"`
	Points             float64  `json:"points"`
	Excluded           bool     `json:"excluded"`
}

type PaperImportDraft struct {
	Answers []Answer          `json:"answers,omitempty"`
	Title   string            `json:"title"`
	Items   []PaperImportItem `json:"items"`
}

type Answer struct {
	ExplanationSources []int                    `json:"explanationSources,omitempty"`
	Label              string                   `json:"label"`
	Sources            []int                    `json:"sources"`
	AnswerKey          AnswerKey                `json:"answerKey"`
	Explanation        questioncontent.Document `json:"explanation,omitempty"`
	GradingNotes       questioncontent.Document `json:"gradingNotes,omitempty"`
}
