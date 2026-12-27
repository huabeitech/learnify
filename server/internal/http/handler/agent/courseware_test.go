package agent

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"learnify/server/internal/config"
	"learnify/server/internal/services/training"
	"learnify/shared/agentapi"
)

func TestCoursewareProjectVerification(t *testing.T) {
	_, svc := testOrganization(t)
	api := remoteTest{t: t, router: gin.New(), worker: uuid.NewString(), token: uuid.NewString()}
	config.SetCurrent(&config.Config{Agent: config.AgentConfig{Token: api.token}})
	Routes(api.router)
	api.call("POST", "/workers/register", "", agentapi.Worker{
		ID: api.worker, Agents: []agentapi.Key{training.CoursewareKey}, Status: agentapi.WorkerReady,
		Capacity: 1, StartedAt: time.Now(), Capabilities: []string{agentapi.CapabilityText},
	}, 200, nil)
	claim := func() agentapi.ProjectCandidate {
		t.Helper()
		api.base, api.lease = "", ""
		var task agentapi.Task
		api.call("POST", "/tasks/claim", uuid.NewString(), nil, 200, &task)
		var in agentapi.ProjectInput
		if task.Key != training.CoursewareKey || json.Unmarshal(task.Input, &in) != nil ||
			len(in.Files) != 4 {
			t.Fatal("invalid project input")
		}
		api.base, api.lease = "/tasks/"+strconv.FormatUint(task.ID, 10), task.LeaseToken
		return agentapi.ProjectCandidate{
			Files:  in.Files,
			Output: json.RawMessage(`{"intent":"generate","reply":"已制作","steps":["finish"]}`),
		}
	}
	id, err := training.TrainingService.StartCourseware(svc, 0, nil, "制作演练", nil, uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	c := claim()
	c.Files["metadata.json"] = `{"title":"演练","passing":60}`
	c.Files["index.html"] = `<button data-action="finish">完成</button>`
	c.Files["app.js"] = `lesson.start({},()=>{document.querySelector("button").onclick=()=>lesson.complete({},1,1)})`
	var preview agentapi.ProjectPreview
	api.call("POST", "/preview", "", c, 200, &preview)
	if len(preview.Files) != 2 || len(preview.Test) != 1 || preview.Test[0] != "finish" {
		t.Fatalf("missing SCORM preview: %s", preview.Error)
	}
	submit := func(report *agentapi.BrowserReport, want int) {
		t.Helper()
		payload, err := json.Marshal(
			agentapi.ProjectUpdate{Activity: "试学", Progress: 100, Candidate: &c, Report: report},
		)
		if err != nil {
			t.Fatal(err)
		}
		api.call("POST", "/commit", uuid.NewString(), agentapi.Commit{Payload: payload}, want, nil)
	}
	finish := func(status agentapi.FinishStatus) {
		t.Helper()
		api.call("POST", "/finish", uuid.NewString(), agentapi.Finish{Status: status}, 200, nil)
	}
	submit(nil, 400)
	pass := &agentapi.BrowserReport{Digest: preview.Digest(), Steps: 1}
	original := c.Output
	c.Output = json.RawMessage(
		`{"intent":"generate","reply":"已制作","steps":["finish"],"verified":true}`,
	)
	submit(pass, 400)
	c.Output = json.RawMessage(`{"intent":"generate","reply":"已制作","steps":["start"]}`)
	submit(pass, 400)
	c.Output = original
	c.Files["style.css"] = "button{display:none}"
	submit(pass, 400)
	c.Files["style.css"] = ""
	submit(pass, 200)
	finish(agentapi.FinishSucceeded)
	first, err := training.TrainingService.Courseware(svc, id)
	if err != nil || first.Revision != 1 || len(first.Turns) != 1 || first.DraftID != 0 {
		t.Fatalf("missing verified revision %+v %v", first, err)
	}

	if err := training.TrainingService.ChatCourseware(svc, id, 1, "调整按钮", uuid.NewString(), nil, first.Turns[0].ID, nil); err != nil {
		t.Fatal(err)
	}
	c = claim()
	c.Files["style.css"] = "button{display:none}"
	c.Output = json.RawMessage(`{"intent":"verify","reply":"检查","steps":["finish"]}`)
	submit(pass, 400)
	c.Output = original
	submit(&agentapi.BrowserReport{Summary: "无法点击按钮", Path: true}, 200)
	finish(agentapi.FinishSucceeded)
	draft, err := training.TrainingService.Courseware(svc, id)
	if err != nil || draft.DraftID == 0 || draft.Revision != 1 {
		t.Fatalf("expected a separate draft %+v %v", draft, err)
	}
	saved, err := training.TrainingService.Snapshot(svc, id, 1)
	if err != nil || !saved.Verified() || saved.CSS != "" {
		t.Fatalf("checked version changed: %v", err)
	}
	if _, err = training.TrainingService.PackCourseware(svc, id, 2); err == nil {
		t.Fatal("exported unchecked draft")
	}

	// A failed repair must preserve the last playable draft, including on a first turn.
	id, err = training.TrainingService.StartCourseware(svc, 0, nil, "再做一份演练", nil, uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	next := claim()
	next.Files = c.Files
	c = next
	payload, err := json.Marshal(agentapi.ProjectUpdate{
		Candidate: &c, Progress: 50, Activity: "正在修复",
		Report: &agentapi.BrowserReport{Summary: "无法点击按钮", Path: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	api.call("POST", "/commit", uuid.NewString(), agentapi.Commit{Payload: payload}, 200, nil)
	finish(agentapi.FinishFailed)
	draft, err = training.TrainingService.Courseware(svc, id)
	if err != nil || draft.DraftID == 0 || draft.Status != "ready" || draft.Revision != 0 {
		t.Fatalf("lost draft after failed repair: %+v %v", draft, err)
	}
	if _, err = training.TrainingService.PreviewCourseware(svc, id, 0, draft.DraftID); err != nil {
		t.Fatal(err)
	}
	if _, err = training.TrainingService.PackCourseware(svc, id, 0); err == nil {
		t.Fatal("exported draft before first verification")
	}
}
