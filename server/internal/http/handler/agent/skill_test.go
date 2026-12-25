package agent

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/shared/agentapi"
)

func TestSkillWorkerLifecycle(t *testing.T) {
	_, svc := testOrganization(t)
	token := uuid.NewString()
	config.SetCurrent(&config.Config{Agent: config.AgentConfig{Token: token}})
	api := remoteTest{t: t, router: gin.New(), worker: uuid.NewString(), token: token}
	Routes(api.router)
	w := agentapi.Worker{
		ID: api.worker, Agents: []agentapi.Key{training.PaperAgentKey}, Status: "ready",
		Capacity: 1, StartedAt: time.Now(),
	}
	api.call("POST", "/workers/register", "", w, 400, nil)
	w.Agents = []agentapi.Key{agentapi.SkillRun}
	w.Capabilities = []string{agentapi.SkillRun.SkillCapability("health-check")}
	api.call("POST", "/workers/register", "", w, 200, nil)
	task := model.AITask{
		CreatedBy:  svc.User,
		RequestKey: uuid.NewString(), RequestHash: "skill-check",
	}
	input := agentapi.SkillInput{
		Skill:   "health-check",
		Payload: json.RawMessage(`{"nonce":"hello"}`),
	}
	if err := aitask.CreateSkill(svc.DB, &task, agentapi.SkillRun, input); err != nil {
		t.Fatal(err)
	}
	// A worker with a different profile for the same named Skill must not claim it.
	w.Capabilities = []string{agentapi.SkillPython.SkillCapability(input.Skill)}
	api.call("POST", "/workers/heartbeat", "", w, 200, nil)
	var mismatch *agentapi.Task
	api.call("POST", "/tasks/claim", uuid.NewString(), nil, 200, &mismatch)
	if mismatch != nil {
		t.Fatal("assigned a task to the wrong Skill profile")
	}
	w.Capabilities = []string{agentapi.SkillRun.SkillCapability(input.Skill)}
	api.call("POST", "/workers/heartbeat", "", w, 200, nil)
	var claimed agentapi.Task
	api.call("POST", "/tasks/claim", uuid.NewString(), nil, 200, &claimed)
	if claimed.ID != task.ID || claimed.Key != agentapi.SkillRun ||
		string(claimed.Input) != task.Input {
		t.Fatalf("unexpected task: %+v", claimed)
	}
	api.base, api.lease = "/tasks/"+strconv.FormatUint(task.ID, 10), claimed.LeaseToken
	api.call(
		"POST",
		"/usage/reserve",
		uuid.NewString(),
		agentapi.Reserve{Tool: "execute_python"},
		400,
		nil,
	)
	api.call("POST", "/usage/reserve", uuid.NewString(), agentapi.Reserve{Model: "test"}, 200, nil)
	api.call(
		"POST",
		"/commit",
		uuid.NewString(),
		agentapi.Commit{Payload: json.RawMessage(`{}`)},
		400,
		nil,
	)
	command := agentapi.Commit{Payload: json.RawMessage(`{"status":"ok"}`)}
	op := uuid.NewString()
	var receipt agentapi.Receipt
	api.call("POST", "/commit", op, command, 200, &receipt)
	if receipt.Revision != 1 {
		t.Fatal(receipt)
	}
	api.call("POST", "/commit", op, command, 200, nil)
	api.call(
		"POST",
		"/commit",
		op,
		agentapi.Commit{Payload: json.RawMessage(`{"status":"tampered"}`)},
		400,
		nil,
	)
	saved, err := svc.Q.AITask.Where(svc.Q.AITask.ID.Eq(task.ID)).First()
	if err != nil || saved.Status != "succeeded" || saved.Result != string(command.Payload) {
		t.Fatalf("unexpected committed task: %+v (%v)", saved, err)
	}
}

func TestScriptBudgetSurvivesLeaseHandoff(t *testing.T) {
	_, svc := testOrganization(t)
	token := uuid.NewString()
	config.SetCurrent(&config.Config{Agent: config.AgentConfig{Token: token}})
	router := gin.New()
	Routes(router)
	task := model.AITask{CreatedBy: svc.User, RequestKey: uuid.NewString(), RequestHash: "budget"}
	in := agentapi.SkillInput{Skill: "compute", Payload: json.RawMessage(`{"value":1}`)}
	if err := aitask.CreateSkill(svc.DB, &task, agentapi.SkillScript, in); err != nil {
		t.Fatal(err)
	}
	claim := func() remoteTest {
		api := remoteTest{t: t, router: router, worker: uuid.NewString(), token: token}
		info := agentapi.Worker{
			ID:           api.worker,
			Agents:       []agentapi.Key{agentapi.SkillScript},
			Status:       "ready",
			Capacity:     1,
			StartedAt:    time.Now(),
			Capabilities: []string{agentapi.SkillScript.SkillCapability(in.Skill)},
		}
		api.call("POST", "/workers/register", "", info, 200, nil)
		var lease agentapi.Task
		api.call("POST", "/tasks/claim", uuid.NewString(), nil, 200, &lease)
		if lease.ID != task.ID {
			t.Fatal("claim failed")
		}
		api.base, api.lease = "/tasks/"+strconv.FormatUint(task.ID, 10), lease.LeaseToken
		return api
	}
	first := claim()
	reserve := agentapi.Reserve{Tool: "run_script"}
	first.call(
		"POST",
		"/usage/reserve",
		uuid.NewString(),
		agentapi.Reserve{Tool: "execute_python"},
		400,
		nil,
	)
	id := uuid.NewString()
	first.call("POST", "/usage/reserve", id, reserve, 200, nil)
	first.call("POST", "/usage/reserve", id, reserve, 200, nil)
	first.call("POST", "/finish", uuid.NewString(), agentapi.Finish{Status: "release"}, 200, nil)
	second := claim()
	second.call(
		"POST",
		"/commit",
		uuid.NewString(),
		agentapi.Commit{Payload: json.RawMessage(`{"value":1}`)},
		400,
		nil,
	)
	first.call("POST", "/usage/reserve", uuid.NewString(), reserve, 409, nil)
	for i := 1; i < agentapi.MaxScriptCalls; i++ {
		second.call("POST", "/usage/reserve", uuid.NewString(), reserve, 200, nil)
	}
	second.call("POST", "/usage/reserve", uuid.NewString(), reserve, 413, nil)
}
