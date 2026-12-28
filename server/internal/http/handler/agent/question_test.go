package agent

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/services"
	"learnify/shared/agentapi"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestQuestionProjectLifecycle(t *testing.T) {
	_, svc := testOrganization(t)
	api := remoteTest{t: t, router: gin.New(), worker: uuid.NewString(), token: uuid.NewString()}
	config.SetCurrent(&config.Config{Agent: config.AgentConfig{Token: api.token}})
	Routes(api.router)
	api.call("POST", "/workers/register", "", agentapi.Worker{
		ID: api.worker, Agents: []agentapi.Key{services.QuestionKey}, Status: agentapi.WorkerReady,
		Capacity: 1, StartedAt: time.Now(), Capabilities: []string{agentapi.CapabilityText},
	}, 200, nil)
	req := dto.GenerateQuestionsRequest{Key: uuid.NewString(), Prompt: "一道单选题", Total: 5}
	id, err := services.QuestionService.Generate(svc, req, nil)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := services.QuestionService.Generate(svc, req, nil); err != nil ||
		again != id {
		t.Fatalf("duplicate submission: %d %v", again, err)
	}
	var task agentapi.Task
	api.call("POST", "/tasks/claim", uuid.NewString(), nil, 200, &task)
	var in agentapi.ProjectInput
	if task.Key != services.QuestionKey || json.Unmarshal(task.Input, &in) != nil ||
		len(in.Files) != 1 {
		t.Fatal("invalid input")
	}
	api.base, api.lease = "/tasks/"+strconv.FormatUint(task.ID, 10), task.LeaseToken
	before, err := services.Activity(svc, id, true, 0, 0)
	if err != nil || before.Status != "running" || before.Task != task.ID {
		t.Fatal(before, err)
	}
	eventID := uuid.NewString()
	for range 2 {
		api.call(
			"POST",
			"/activity",
			eventID,
			agentapi.Activity{Code: "questions", Count: 1, Draft: []string{"1+1 等于几？"}},
			200,
			nil,
		)
	}
	api.call(
		"POST",
		"/activity",
		uuid.NewString(),
		agentapi.Activity{Code: "model_reasoning"},
		400,
		nil,
	)
	feed, err := services.Activity(svc, id, true, task.ID, before.Cursor)
	if err != nil || len(feed.Events) != 1 || feed.Events[0].Count != 1 ||
		feed.Cursor <= before.Cursor {
		t.Fatal(feed, err)
	}
	if _, err = services.Activity(services.NewScope(svc.DB, uuid.NewString()), id, true, task.ID, 0); err == nil {
		t.Fatal("another author accessed progress")
	}
	c := agentapi.ProjectCandidate{
		Files:  in.Files,
		Output: json.RawMessage(`{"mode":"replace","count":1,"title":"运算","reply":"完成"}`),
	}
	submit := func(want int) {
		t.Helper()
		payload, err := json.Marshal(agentapi.ProjectUpdate{Progress: 100, Candidate: &c})
		if err != nil {
			t.Fatal(err)
		}
		api.call("POST", "/commit", uuid.NewString(), agentapi.Commit{Payload: payload}, want, nil)
	}
	var preview agentapi.ProjectPreview
	api.call("POST", "/preview", "", c, 200, &preview)
	if preview.Error == "" {
		t.Fatal("no repair feedback for empty paper")
	}
	submit(400)
	c.Files["changes.jsonl"] = `{"kind":"single_choice","stem":"1+1 等于几？","options":["1","2"],"correct":[2],"explanation":"两个一合成二","points":5}`
	api.call("POST", "/preview", "", c, 200, &agentapi.ProjectPreview{})
	submit(200)
	api.call(
		"POST",
		"/finish",
		uuid.NewString(),
		agentapi.Finish{Status: agentapi.FinishSucceeded},
		200,
		nil,
	)
	v, err := services.QuestionService.Studio(svc, id, 0)
	if err != nil || v.Status != "review" || v.Revision != 1 || len(v.Items) != 1 ||
		uuid.Validate(v.Items[0].Key) != nil ||
		v.PaperID != nil {
		t.Fatalf("invalid draft %+v %v", v, err)
	}
	req = dto.GenerateQuestionsRequest{
		ID:       id,
		Key:      uuid.NewString(),
		Prompt:   "重出",
		Revision: 1,
		Focus:    v.Items[0].Key,
	}
	if _, err = services.QuestionService.Generate(svc, req, nil); err != nil {
		t.Fatal(err)
	}
	if err = services.QuestionService.Cancel(svc, id); err != nil {
		t.Fatal(err)
	}
	after, err := services.QuestionService.Studio(svc, id, 0)
	if err != nil || after.Revision != 1 || after.Status == "generating" || len(after.Items) != 1 ||
		after.Items[0].Key != req.Focus {
		t.Fatalf("lost draft after cancellation: %+v %v", after, err)
	}
}
