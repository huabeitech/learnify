package integration

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/shared/question/answers"
	content "learnify/shared/question/content"
	gen "learnify/shared/questiongen"

	"github.com/google/uuid"
)

func TestQuestionGenerationReviewAndPublish(t *testing.T) {
	f := newTrainingFixture(t)
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f.call(
		"POST",
		"/api/v1/org/training/question-generations",
		f.peerToken,
		"{}",
		httpx.CodeForbidden,
		nil,
	)
	f.call(
		"POST",
		"/api/v1/org/training/question-generations",
		f.token,
		"{}",
		httpx.CodeInvalidParam,
		nil,
	)
	if count, err := f.svc.Q.AITask.Count(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	row := model.QuestionGeneration{
		CreatedBy: f.svc.User,
		Title:     "测试卷", Revision: 1,
		Status:    "ready",
		Sources:   "[]",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	check(f.svc.Q.QuestionGeneration.Create(&row))
	draft := struct {
		Title string     `json:"title"`
		Items []gen.Item `json:"items"`
	}{Title: row.Title, Items: []gen.Item{
		{
			Kind:    "single_choice",
			Stem:    "单选",
			Options: []string{"甲", "乙"},
			Correct: []int{2},
			Points:  10,
		},
		{
			Kind:    "multiple_choice",
			Stem:    "多选",
			Options: []string{"甲", "乙", "丙"},
			Correct: []int{1, 3},
			Points:  10,
		},
		{
			Kind:    "true_false",
			Stem:    "判断",
			Options: []string{"正确", "错误"},
			Correct: []int{1},
			Points:  10,
		},
		{
			Kind:   "fill_blank",
			Stem:   "填空____",
			Blanks: []answers.BlankSetting{{Answer: "甲"}},
			Points: 10,
		},
		{Kind: "essay", Stem: "简答", Reference: "示例", Grading: "按要点计分", Points: 10},
	}}
	duplicate := draft.Items[0]
	duplicate.Excluded, duplicate.Issue = true, "题目重复"
	draft.Items = append(draft.Items, duplicate)
	for i := range draft.Items {
		draft.Items[i].Key = uuid.NewString()
	}
	data, err := json.Marshal(draft)
	check(err)
	check(f.svc.Q.QuestionGenerationTurn.Create(&model.QuestionGenerationTurn{
		GenerationID: row.ID, Revision: &row.Revision, Snapshot: string(data),
	}))
	path := fmt.Sprintf("/api/v1/org/training/question-generations/%d", row.ID)
	f.call("GET", path, f.peerToken, "", httpx.CodeForbidden, nil)
	for _, token := range []string{f.graderToken, f.otherToken} {
		f.call("GET", path, token, "", httpx.CodeNotFound, nil)
	}
	var v dto.QuestionStudioResponse
	f.call("GET", path, f.token, "", httpx.CodeOK, &v)
	if v.Revision != 1 || len(v.Items) != 6 || !v.Items[5].Excluded || v.Items[5].Issue == "" {
		t.Fatal(v)
	}
	f.call("POST", path+"/edit", f.token, `{"revision":1,"title":"新名称"}`, httpx.CodeOK, nil)
	f.call("POST", path+"/publish", f.token, `{"revision":1}`, httpx.CodeConflict, nil)
	f.call("POST", path+"/edit", f.token, `{"revision":2,"restore":1}`, httpx.CodeOK, nil)
	check(
		services.KnowledgePointService.Save(f.svc, 0, dto.KnowledgePointInput{Name: "基础"}),
	)
	points, err := services.KnowledgePointService.List(f.svc)
	check(err)
	var response struct {
		Editable []dto.Question          `json:"editable"`
		Preview  []struct{ Stem string } `json:"preview"`
		Edits    json.RawMessage         `json:"edits"`
	}
	f.call("GET", path, f.token, "", httpx.CodeOK, &response)
	if response.Editable[0].Options[1].ID != 2 ||
		response.Editable[3].Stem.BlankIDs()[0] != "blank1" ||
		response.Editable[3].AnswerKey.Blanks["blank1"].Alternatives == nil {
		t.Fatal(response)
	}
	edited := dto.Question{
		Kind: "multiple_choice", AllowShuffle: true,
		Stem: content.Document(
			`{"schemaVersion":1,"doc":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"新题干","marks":[{"type":"bold"}]}]}]}}`,
		),
		Options: []dto.Choice{
			{ID: 4, Content: content.FromText("甲")},
			{ID: 7, Content: content.FromText("乙")},
			{ID: 9, Content: content.FromText("丙")},
		},
		AnswerKey:         dto.AnswerKey{OptionIDs: []uint64{4, 9}},
		KnowledgePointIDs: []uint64{points[0].ID},
	}
	edit := func(code int) {
		raw, err := json.Marshal(
			dto.QuestionStudioActionRequest{
				Revision: 3,
				Key:      draft.Items[0].Key,
				Question: &edited,
				Points:   12,
			},
		)
		check(err)
		f.call("POST", path+"/edit", f.token, string(raw), code, nil)
	}
	edited.ID = uuid.NewString()
	edit(httpx.CodeInvalidParam)
	edited.ID = ""
	edit(httpx.CodeOK)
	edit(httpx.CodeConflict)
	f.call("GET", path, f.token, "", httpx.CodeOK, &response)
	if response.Edits != nil {
		t.Fatal("studio detail exposed the internal edit snapshot")
	}
	if !strings.Contains(response.Preview[0].Stem, "新题干") ||
		!strings.Contains(string(response.Editable[0].Stem), "bold") ||
		response.Editable[0].Options[2].ID != 9 {
		t.Fatal(response)
	}
	f.call("GET", path, f.token, "", httpx.CodeOK, &v)
	if !v.Items[0].Manual || v.Items[0].Points != 12 || v.Items[0].Correct[1] != 3 ||
		v.Items[0].Topic != "基础" {
		t.Fatal(v.Items[0])
	}
	f.call("POST", path+"/edit", f.token, `{"revision":4,"restore":1}`, httpx.CodeOK, nil)
	f.call("POST", path+"/edit", f.token, `{"revision":5,"restore":4}`, httpx.CodeOK, nil)
	for range 2 {
		f.call("POST", path+"/publish", f.token, `{"revision":6,"paper":true}`, httpx.CodeOK, nil)
	}
	f.call("GET", path, f.token, "", httpx.CodeOK, &v)
	if v.Title != "测试卷" || v.PaperID == nil || v.Status != "published" {
		t.Fatal(v)
	}
	q := f.svc.Q.QuestionGenerationItem
	item, e := q.Where(q.GenerationID.Eq(row.ID), q.ItemKey.Eq(draft.Items[0].Key)).First()
	check(e)
	saved, e := services.QuestionService.Source(f.svc, *item.QuestionID)
	check(e)
	if !saved.AllowShuffle || !strings.Contains(string(saved.Stem), "bold") ||
		len(saved.KnowledgePointIDs) != 1 ||
		saved.KnowledgePointIDs[0] != points[0].ID ||
		len(saved.AnswerKey.OptionIDs) != 2 ||
		saved.AnswerKey.OptionIDs[1] != saved.Options[2].ID {
		t.Fatal(saved)
	}
	n, e := q.Where(q.GenerationID.Eq(row.ID), q.QuestionID.IsNotNull()).Count()
	check(e)
	if n != 5 {
		t.Fatalf("published %d questions", n)
	}
}
