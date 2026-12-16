package paperimport

import (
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

type PaperSourceBlock struct {
	Version     string `json:"version,omitempty"`
	Region      []int  `json:"region,omitempty"`
	ID          int    `json:"id"`
	MaterialKey string `json:"materialKey"`
	Location    string `json:"location"`
	Page        int    `json:"page,omitempty"`
	Text        string `json:"text"`
	Unreadable  bool   `json:"unreadable,omitempty"`
}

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
	Title string            `json:"title"`
	Items []PaperImportItem `json:"items"`
}

type PaperImportProgress struct {
	Activity            string `json:"activity"`
	PagesRead           int    `json:"pagesRead"`
	TotalPages          int    `json:"totalPages,omitempty"`
	CanIgnoreUnreadable bool   `json:"canIgnoreUnreadable"`
}

type PaperMaterial struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Pasted bool   `json:"pasted"`
}
