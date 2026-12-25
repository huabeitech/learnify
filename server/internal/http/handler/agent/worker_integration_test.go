package agent

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/services/aitask"
	"learnify/shared/agentapi"
)

// Opt in with an absolute Worker binary path, AGENT_SKILLS_DIR and a test model.
// The subprocess uses its normal registration, polling and accounting paths.
func TestWorkerRoundTrip(t *testing.T) {
	binary := os.Getenv("LEARNIFY_TEST_WORKER")
	if binary == "" {
		t.Skip("requires a Worker binary and a test model")
	}
	_, svc := testOrganization(t)
	token := uuid.NewString()
	config.SetCurrent(&config.Config{Agent: config.AgentConfig{Token: token}})
	router := gin.New()
	Routes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	task := model.AITask{CreatedBy: svc.User, RequestKey: uuid.NewString(), RequestHash: "probe"}
	input := agentapi.SkillInput{Skill: "health-check", Payload: json.RawMessage(`{"probe":true}`)}
	if err := aitask.CreateSkill(svc.DB, &task, agentapi.SkillRun, input); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "AGENT_TOKEN="+token, "LEARNIFY_SERVER_URL="+server.URL)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	for ctx.Err() == nil {
		saved, err := svc.Q.AITask.Where(svc.Q.AITask.ID.Eq(task.ID)).First()
		if err != nil {
			t.Fatal(err)
		}
		switch saved.Status {
		case "queued", "running":
			time.Sleep(100 * time.Millisecond)
		case "succeeded":
			var data struct{ Status string }
			if json.Unmarshal([]byte(saved.Result), &data) != nil || data.Status != "ok" {
				t.Fatal("unexpected health-check result")
			}
			run, err := svc.Q.AITaskRun.Where(svc.Q.AITaskRun.TaskID.Eq(task.ID)).First()
			if err != nil || run.Status != "succeeded" || run.ModelCalls < 1 {
				t.Fatalf("invalid execution accounting: %v", err)
			}
			t.Logf(
				"model calls=%d input=%d output=%d",
				run.ModelCalls,
				run.InputTokens,
				run.OutputTokens,
			)
			return
		default:
			t.Fatalf("task %s: %s", saved.Status, saved.ErrorCode)
		}
	}
	t.Fatal(ctx.Err())
}
