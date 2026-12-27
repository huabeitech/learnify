package agent

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"learnify/server/internal/config"
	tr "learnify/server/internal/services/training"
	"learnify/shared/agentapi"
	"learnify/shared/paperimport"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	content "learnify/shared/question/content"
)

func TestPaperImportLifecycle(t *testing.T) {
	_, svc := testOrganization(t)
	token := uuid.NewString()
	config.SetCurrent(
		&config.Config{
			AppEnv:  "test",
			Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
			Agent:   config.AgentConfig{Token: token},
		},
	)
	api := remoteTest{t: t, router: gin.New(), worker: uuid.NewString(), token: token}
	Routes(api.router)
	w := agentapi.Worker{
		ID:           api.worker,
		Agents:       []agentapi.Key{agentapi.SkillRun},
		Capabilities: []string{"text"},
		Capacity:     1,
		StartedAt:    time.Now(),
		Status:       "ready",
	}
	api.call("POST", "/workers/register", "", w, 200, nil)
	file := paperimport.File{Name: paperimport.PastedName, Data: []byte("1. 请简述水循环。")}
	if _, err := tr.TrainingService.SubmitPaperImport(svc, uuid.NewString(), file); err == nil {
		t.Fatal("accepted worker without the Skill")
	}
	w.Agents = []agentapi.Key{paperimport.Key}
	api.call("POST", "/workers/register", "", w, 200, nil)
	id, err := tr.TrainingService.SubmitPaperImport(svc, uuid.NewString(), file)
	if err != nil {
		t.Fatal(err)
	}
	var task agentapi.Task
	api.call("POST", "/tasks/claim", uuid.NewString(), nil, 200, &task)
	if task.Key != paperimport.Key {
		t.Fatal("paper task not claimed")
	}
	api.base, api.lease = "/tasks/"+strconv.FormatUint(task.ID, 10), task.LeaseToken
	var input []byte
	api.call("GET", "/inputs/1", "", nil, 200, &input)
	if !bytes.Equal(input, file.Data) {
		t.Fatal("wrong material")
	}
	api.call("PUT", "/assets/preview.pdf", "", []byte("%PDF-1.4\n%%EOF"), 400, nil)
	api.call("PUT", "/assets/image.png", "", []byte("not a png"), 400, nil)
	var data bytes.Buffer
	if err = png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	var asset agentapi.Receipt
	api.call("PUT", "/assets/image.png", "", data.Bytes(), 200, &asset)
	if asset.Asset == "" {
		t.Fatal("missing asset")
	}
	batch := paperimport.Batch{
		Progress: paperimport.PaperImportProgress{PagesRead: 1, TotalPages: 1},
		Blocks:   []paperimport.PaperSourceBlock{{ID: 1, MaterialKey: "1", Text: string(input)}},
		Results: []agentapi.DocumentResult[paperimport.PaperImportDraft]{
			{Targets: []int{1}, Data: paperimport.PaperImportDraft{
				Title: "科学",
				Items: []paperimport.PaperImportItem{
					{
						Key:     "1",
						Label:   "1",
						Sources: []int{2},
						Question: paperimport.Question{
							Kind: "essay",
							Stem: content.Document(
								`{"schemaVersion":1,"doc":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"请简述水循环。"},{"type":"inlineImage","attrs":{"assetId":"` + asset.Asset + `","alt":"图"}}]}]}}`,
							),
						},
					},
				},
			}},
		},
	}
	commit := func(status int) {
		payload, err := json.Marshal(batch)
		if err != nil {
			t.Fatal(err)
		}
		api.call(
			"POST",
			"/commit",
			uuid.NewString(),
			agentapi.Commit{Payload: payload, Checkpoint: json.RawMessage(`{"next":1}`)},
			status,
			nil,
		)
	}
	commit(400)
	batch.Results[0].Data.Items[0].Sources = []int{1}
	batch.Results[0].Data.Answers = []paperimport.Answer{
		{
			Label:     "1",
			Sources:   []int{1},
			AnswerKey: paperimport.AnswerKey{Reference: content.FromText("A")},
		},
		{
			Label:     "1",
			Sources:   []int{1},
			AnswerKey: paperimport.AnswerKey{Reference: content.FromText("B")},
		},
	}
	commit(200)
	var cp agentapi.Checkpoint
	api.call("GET", "/checkpoint", "", nil, 200, &cp)
	if cp.Revision != 1 {
		t.Fatal(cp)
	}
	api.call("POST", "/finish", uuid.NewString(), agentapi.Finish{Status: "succeeded"}, 200, nil)
	d, err := tr.TrainingService.PaperImport(svc, id)
	if err != nil || d.Status != "review" || d.Revision != 1 || d.ItemCount != 1 {
		t.Fatalf("review: %+v %v", d, err)
	}
	if uuid.Validate(d.Draft.Items[0].Key) != nil || d.MatchedCount != 0 ||
		d.Draft.Items[0].Question.AnswerKey.Reference != "" {
		t.Fatal("expected UUID and unresolved conflicting answers")
	}
	paperID, err := tr.TrainingService.PublishPaperImport(svc, id, d.Revision)
	if err != nil || paperID == 0 {
		t.Fatalf("publish: %v", err)
	}
}
