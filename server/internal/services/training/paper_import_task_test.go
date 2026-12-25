package training

import (
	"slices"
	"testing"

	"learnify/shared/agentapi"
	"learnify/shared/paperimport"
	content "learnify/shared/question/content"
)

func TestPaperDraftKeepsInlineAnswerAndAddsSeparateExplanation(t *testing.T) {
	inline := content.FromText("inline answer")
	explanation := content.FromText("separate explanation")
	batch := paperimport.Batch{
		Progress: agentapi.DocumentProgress{PagesRead: 3, TotalPages: 3},
		Blocks:   []agentapi.SourceBlock{{ID: 1}, {ID: 2}, {ID: 3}},
		Results: []agentapi.DocumentResult[paperimport.PaperImportDraft]{
			{Targets: []int{1}, Data: paperimport.PaperImportDraft{
				Items: []paperimport.PaperImportItem{{
					Label:         "1",
					Sources:       []int{1},
					AnswerSources: []int{1},
					Question: paperimport.Question{
						Kind:      "essay",
						Stem:      content.FromText("question"),
						AnswerKey: paperimport.AnswerKey{Reference: inline},
					},
				}},
			}},
			{Targets: []int{2, 3}, Data: paperimport.PaperImportDraft{
				Items: []paperimport.PaperImportItem{},
				Answers: []paperimport.Answer{{
					Label:   "1",
					Sources: []int{2},
					AnswerKey: paperimport.AnswerKey{
						Reference: content.FromText("separate answer"),
					},
					Explanation:        explanation,
					ExplanationSources: []int{3},
				}},
			}},
		},
	}
	draft, err := assemblePaperDraft(1, batch)
	if err != nil {
		t.Fatal(err)
	}
	item := draft.Items[0]
	if item.Question.AnswerKey.Reference != inline || !slices.Equal(item.AnswerSources, []int{1}) {
		t.Fatal("inline answer changed")
	}
	if item.Question.Explanation != explanation ||
		!slices.Equal(item.ExplanationSources, []int{3}) {
		t.Fatal("separate explanation or its source was lost")
	}
}
