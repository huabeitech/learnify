package dto

import (
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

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
