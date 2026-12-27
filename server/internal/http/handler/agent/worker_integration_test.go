package agent

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/shared/agentapi"
	"learnify/shared/paperimport"
)

// Opt in with an absolute Worker binary path, AGENT_SKILLS_DIR and a test model.
// The subprocess uses its normal registration, polling and accounting paths.
func startWorker(t *testing.T) (context.Context, *training.Scope) {
	t.Helper()
	binary := os.Getenv("LEARNIFY_TEST_WORKER")
	if binary == "" {
		t.Skip("requires a Worker binary and a test model")
	}
	_, svc := testOrganization(t)
	token := uuid.NewString()
	config.SetCurrent(
		&config.Config{
			AppEnv:  "test",
			Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
			Agent:   config.AgentConfig{Token: token},
		},
	)
	router := gin.New()
	Routes(router)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 240*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, binary)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "AGENT_TOKEN="+token, "LEARNIFY_SERVER_URL="+server.URL)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); _ = cmd.Wait() })
	return ctx, svc
}

func TestWorkerRoundTrip(t *testing.T) {
	ctx, svc := startWorker(t)
	task := model.AITask{CreatedBy: svc.User, RequestKey: uuid.NewString(), RequestHash: "probe"}
	input := agentapi.SkillInput{Skill: "health-check", Payload: json.RawMessage(`{"probe":true}`)}
	if err := aitask.CreateSkill(svc.DB, &task, agentapi.SkillRun, input); err != nil {
		t.Fatal(err)
	}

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

func TestPaperWorkerRoundTrip(t *testing.T) {
	ctx, svc := startWorker(t)
	// Separate materials force a batch boundary between the heading and the answer sheet.
	var files []paperimport.File
	for i, text := range []string{
		"自然科学试卷（每题2分）\n1. 单选题：地球的卫星是哪一个？ A. 太阳 B. 月球",
		"2. 多选题：下列哪些是哺乳动物？ A. 鲸 B. 鲨鱼 C. 猫",
		"3. 判断题：地球绕太阳公转。",
		"4. 填空题：水的化学式是____。",
		"5. 简答题：简述植物光合作用的意义。",
	} {
		var doc bytes.Buffer
		z := zip.NewWriter(&doc)
		f, err := z.Create("word/document.xml")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = fmt.Fprintf(f, "<document><p><t>%s</t></p></document>", text); err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		files = append(
			files,
			paperimport.File{Name: fmt.Sprintf("%d.docx", i+1), Data: doc.Bytes()},
		)
	}
	files = append(
		files,
		paperimport.File{
			Name: paperimport.PastedName,
			Data: []byte("参考答案：1.B  2.AC  3.正确  4.H2O  5.产生氧气并合成有机物。"),
		},
	)
	for {
		workers, err := aitask.Available(svc.DB, training.PaperAgentKey)
		if err != nil {
			t.Fatal(err)
		}
		if workers.Supports(paperimport.Requirements(files)...) {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("paper worker unavailable")
		}
		time.Sleep(100 * time.Millisecond)
	}
	id, err := training.TrainingService.SubmitPaperImport(svc, uuid.NewString(), files...)
	if err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		d, err := training.TrainingService.PaperImport(svc, id)
		if err != nil {
			t.Fatal(err)
		}
		switch d.Status {
		case "queued", "running":
			time.Sleep(100 * time.Millisecond)
		case "review":
			if d.ItemCount != 5 || d.PendingCount != 0 || d.TotalPoints != 10 ||
				d.MatchedCount != 5 {
				t.Fatalf(
					"unexpected review: items=%d pending=%d points=%v matched=%d",
					d.ItemCount,
					d.PendingCount,
					d.TotalPoints,
					d.MatchedCount,
				)
			}
			for i, ids := range [][]uint64{{2}, {1, 3}, {1}} {
				if !slices.Equal(d.Draft.Items[i].Question.AnswerKey.OptionIDs, ids) {
					t.Fatalf("incorrect answer for question %d", i+1)
				}
			}
			if len(d.Draft.Items[3].Question.AnswerKey.Blanks) != 1 ||
				d.Draft.Items[4].Question.AnswerKey.Reference.Text() == "" {
				t.Fatal("missing written answers")
			}
			paperID, err := training.TrainingService.PublishPaperImport(svc, id, d.Revision)
			if err != nil || paperID == 0 {
				t.Fatalf("publish failed: %v", err)
			}
			return
		default:
			t.Fatalf("import %s: %s", d.Status, d.Error)
		}
	}
	t.Fatal(ctx.Err())
}

func TestProjectActivityRoundTrip(t *testing.T) {
	for _, questions := range []bool{true, false} {
		t.Run(
			map[bool]string{true: "questions", false: "courseware"}[questions],
			func(t *testing.T) {
				ctx, s := startWorker(t)
				var id uint64
				var err error
				for ctx.Err() == nil {
					n, e := s.Q.AIWorker.Where(s.Q.AIWorker.Status.In("ready", "degraded")).Count()
					if e != nil {
						t.Fatal(e)
					}
					if n > 0 {
						break
					}
					time.Sleep(250 * time.Millisecond)
				}
				if questions {
					id, err = training.TrainingService.GenerateQuestions(s,
						training.StudioRequest{
							Key:    uuid.NewString(),
							Prompt: "生成三道关于办公消防安全的判断题，每题5分",
							Total:  15,
						},
						nil,
					)
				} else {
					id, err = training.TrainingService.StartCourseware(s, 0, nil, "制作一份简短的办公室消防安全课件，两个章节，一道互动练习，无需插图", nil, uuid.NewString())
				}
				if err != nil {
					t.Fatal(err)
				}
				var cursor, task uint64
				seen := map[string]bool{}
				for ctx.Err() == nil {
					f, e := training.TrainingService.Activity(s, id, questions, task, cursor)
					if e != nil {
						t.Fatal(e)
					}
					for _, event := range f.Events {
						seen[event.Code] = true
						t.Log(event.Code, event.Count)
					}
					task, cursor = f.Task, f.Cursor
					if f.Status == "succeeded" {
						if !seen["model"] || !seen["checking"] || !seen["write_file"] {
							t.Fatal(seen)
						}
						return
					}
					if f.Status != "running" && f.Status != "queued" {
						t.Fatal(f.Status)
					}
					time.Sleep(250 * time.Millisecond)
				}
				t.Fatal(ctx.Err())
			},
		)
	}
}
