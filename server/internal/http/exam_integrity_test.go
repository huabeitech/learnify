package http

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services/training"
)

func backdateExamStart(t *testing.T, svc *training.Scope, id string) {
	t.Helper()
	a := svc.Q.ExamAttempt
	if _, err := a.Where(a.ID.Eq(id)).UpdateSimple(a.StartedAt.Value(time.Now().Add(-time.Minute))); err != nil {
		t.Fatal(err)
	}
}

func TestExamWindowTransferAndReview(t *testing.T) {
	f := newExamTestSetup(t)
	f.input.Publish = true
	f.input.Integrity = dto.ExamIntegrity{
		Watermark: true,
		Switching: &dto.SwitchPolicy{Seconds: 5, Limit: 2, Action: "warn"},
	}
	id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
	if err != nil {
		t.Fatal(err)
	}
	base := "/api/v1/org/exams/" + id
	key := f.svc.ExamWindow
	f.svc.ExamWindow = ""
	f.call("POST", base+"/start", f.token, `{"attemptNo":1}`, httpx.CodeOK, nil)
	type view struct {
		Active *struct {
			ID        string
			Items     []struct{ ID uint64 }
			Watermark string
		}
	}
	var detail view
	f.call("GET", base, f.token, "", httpx.CodeOK, &detail)
	if detail.Active == nil || len(detail.Active.Items) != 0 {
		t.Fatal("unclaimed paper exposed")
	}
	attempt := detail.Active.ID
	backdateExamStart(t, f.svc, attempt)
	path := base + "/attempts/" + attempt
	audit := "/api/v1/org/training/exams/" + id + "/attempts/" + attempt + "/integrity"
	f.call("POST", path+"/submit", f.token, "", httpx.CodeConflict, nil)
	f.call("GET", audit, f.graderToken, "", httpx.CodeNotFound, nil)
	f.svc.ExamWindow = key
	sync := func(body string) dto.ExamWindowState {
		var state dto.ExamWindowState
		f.call("POST", path+"/window", f.token, body, httpx.CodeOK, &state)
		return state
	}
	opened := sync(`{"action":"open"}`)
	if opened.State != "active" {
		t.Fatal(opened)
	}
	f.call("GET", base, f.token, "", httpx.CodeOK, &detail)
	if len(detail.Active.Items) != 1 || detail.Active.Watermark == "" {
		t.Fatal(detail)
	}
	event := func(action, eventID string, ms int) string {
		return fmt.Sprintf(
			`{"action":%q,"eventId":%q,"position":1,"durationMillis":%d}`,
			action,
			eventID,
			ms,
		)
	}
	sync(event("hide", uuid.NewString(), 0))
	if got := sync(event("return", uuid.NewString(), 100000)); got.Count != 0 {
		t.Fatal(got)
	}
	if got := sync(event("return", uuid.NewString(), 4999)); got.Count != 0 {
		t.Fatal(got)
	}
	first := uuid.NewString()
	sync(event("hide", first, 0))
	for range 2 {
		if got := sync(event("return", first, 5000)); got.Count != 1 {
			t.Fatal(got)
		}
	}
	f.svc.ExamWindow = uuid.NewString()
	if got := sync(`{"action":"open"}`); got.State != "occupied" {
		t.Fatal(got)
	}
	var locked view
	f.call("GET", base, f.token, "", httpx.CodeOK, &locked)
	if len(locked.Active.Items) != 0 {
		t.Fatal("second window obtained paper")
	}
	if got := sync(`{"action":"takeover","version":0}`); got.State != "revoked" {
		t.Fatal(got)
	}
	next := f.svc.ExamWindow
	if got := sync(fmt.Sprintf(`{"action":"takeover","version":%d}`, opened.Version)); got.State != "active" ||
		got.Count != 1 {
		t.Fatal(got)
	}
	f.svc.ExamWindow = key
	f.call("POST", path+"/submit", f.token, "", httpx.CodeConflict, nil)
	f.call(
		"PUT",
		path+"/current-question",
		f.token,
		`{"currentPaperItemId":1}`,
		httpx.CodeConflict,
		nil,
	)
	f.call("PUT", path+"/answers/1", f.token, `{"revision":0}`, httpx.CodeConflict, nil)
	if got := sync(event("return", uuid.NewString(), 8000)); got.State != "revoked" {
		t.Fatal(got)
	}
	f.svc.ExamWindow = next
	if got := sync(event("return", uuid.NewString(), 11000)); got.State != "active" ||
		got.Count != 2 {
		t.Fatal(got)
	}
	f.call("POST", path+"/submit", f.token, "", httpx.CodeOK, nil)
	f.call("GET", audit, f.token, "", httpx.CodeForbidden, nil)
	f.call("GET", audit, f.otherToken, "", httpx.CodeNotFound, nil)
	f.call("GET", audit, f.peerToken, "", httpx.CodeForbidden, nil)
	f.call("GET", audit, "", "", httpx.CodeUnauthorized, nil)
	var result dto.ExamIntegrityDetail
	f.call("GET", audit, f.graderToken, "", httpx.CodeOK, &result)
	if result.Count != 2 || result.TotalMillis != 16000 || result.LongestMillis != 11000 ||
		result.Status != "pending" ||
		len(result.Events) != 6 {
		t.Fatalf("%+v", result)
	}
	e := f.svc.Q.Exam
	if _, err := e.Where(e.ID.Eq(id)).UpdateSimple(e.EndAt.Value(time.Now().AddDate(0, 0, -91))); err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		if err := training.ClearExamEvents(t.Context(), f.db); err != nil {
			t.Fatal(err)
		}
	}
	cleanup()
	f.call(
		"POST",
		audit,
		f.graderToken,
		`{"revision":0,"decision":"completed","note":" "}`,
		httpx.CodeInvalidParam,
		nil,
	)
	follow := `{"revision":0,"decision":"follow_up","note":"核实记录"}`
	f.call("POST", audit, f.token, follow, httpx.CodeForbidden, nil)
	f.call("POST", audit, f.graderToken, follow, httpx.CodeOK, nil)
	f.call("POST", audit, f.graderToken, follow, httpx.CodeConflict, nil)
	f.call(
		"POST",
		audit,
		f.graderToken,
		`{"revision":1,"decision":"completed","note":"确认无误"}`,
		httpx.CodeOK,
		nil,
	)
	f.call("GET", audit, f.graderToken, "", httpx.CodeOK, &result)
	if result.Status != "completed" || result.Cleared || len(result.Events) != 8 {
		t.Fatal(result)
	}
	cleanup()
	f.call("GET", audit, f.graderToken, "", httpx.CodeOK, &result)
	if !result.Cleared || len(result.Events) != 2 || result.Count != 2 {
		t.Fatal(result)
	}
}

func TestExamForcedSubmission(t *testing.T) {
	f := newExamTestSetup(t)
	f.input.Publish = true
	rule := &dto.SwitchPolicy{Seconds: 1, Limit: 1, Action: "force"}
	f.input.Integrity.Switching = rule
	id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
	if err != nil {
		t.Fatal(err)
	}
	if err = training.TrainingService.StartLearnerExam(f.svc, id, 1); err != nil {
		t.Fatal(err)
	}
	data, err := training.TrainingService.LearnerExam(f.svc, id)
	if err != nil {
		t.Fatal(err)
	}
	paper := data.Active
	backdateExamStart(t, f.svc, paper.ID)
	item := paper.Items[0]
	answer := dto.LearnerExamAnswer{Answer: &dto.Answer{OptionIDs: []uint64{item.Options[0].ID}}}
	if _, err = training.TrainingService.SaveLearnerExamAnswer(f.svc, id, paper.ID, item.ID, answer); err != nil {
		t.Fatal(err)
	}
	ev := dto.ExamWindowRequest{
		Action:         "return",
		Position:       1,
		DurationMillis: 1000,
		EventID:        uuid.NewString(),
	}
	for range 2 {
		got, err := training.TrainingService.SyncExamWindow(f.svc, id, paper.ID, ev)
		if err != nil || got.State != "submitted" || got.Count != 1 {
			t.Fatal(got, err)
		}
	}
	if err = training.TrainingService.SubmitLearnerExam(f.svc, id, paper.ID); err != nil {
		t.Fatal(err)
	}
	data, err = training.TrainingService.LearnerExam(f.svc, id)
	if err != nil || data.Active != nil || data.NextAttempt != 2 ||
		data.Attempts[0].SavedCount != 1 ||
		data.Attempts[0].Score != nil ||
		*data.Attempts[0].SubmitType != enums.ExamSubmitTypeForced {
		t.Fatal(data, err)
	}
	result, err := training.TrainingService.ExamAttemptDetail(f.grader, id, paper.ID)
	if err != nil || result.Score == nil || *result.Score != 2 {
		t.Fatal(result, err)
	}
}
