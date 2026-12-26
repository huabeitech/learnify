package http

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services/training"
	"learnify/shared/question/answers"
	gen "learnify/shared/questiongen"
)

func TestQuestionGenerationReviewAndPublish(t *testing.T) {
	f := newExamTestSetup(t)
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
	draft := training.StudioDraft{Title: row.Title, Items: []gen.Item{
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
	var v training.StudioView
	f.call("GET", path, f.token, "", httpx.CodeOK, &v)
	if v.Revision != 1 || len(v.Items) != 6 || !v.Items[5].Excluded || v.Items[5].Issue == "" {
		t.Fatal(v)
	}
	f.call("POST", path+"/edit", f.token, `{"revision":1,"title":"新名称"}`, httpx.CodeOK, nil)
	f.call("POST", path+"/publish", f.token, `{"revision":1}`, httpx.CodeConflict, nil)
	f.call("POST", path+"/edit", f.token, `{"revision":2,"restore":1}`, httpx.CodeOK, nil)
	for range 2 {
		f.call("POST", path+"/publish", f.token, `{"revision":3,"paper":true}`, httpx.CodeOK, nil)
	}
	f.call("GET", path, f.token, "", httpx.CodeOK, &v)
	if v.Title != "测试卷" || v.PaperID == nil || v.Status != "published" {
		t.Fatal(v)
	}
	q := f.svc.Q.QuestionGenerationItem
	n, e := q.Where(q.GenerationID.Eq(row.ID), q.QuestionID.IsNotNull()).Count()
	check(e)
	if n != 5 {
		t.Fatalf("published %d questions", n)
	}
}
