package agent

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/server/internal/storage"
	"learnify/server/internal/task"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
	"learnify/shared/paperimport"
	questioncontent "learnify/shared/question/content"
)

func testWorker(t *testing.T, db *gorm.DB) aitask.Worker {
	t.Helper()
	w := aitask.Worker{
		ID:           uuid.NewString(),
		Capabilities: []string{"text", "pdf", "docx"},
		Registry:     aitask.Registry{training.PaperAgentKey: training.PaperTask()},
	}
	if err := w.Report(db, model.AIWorker{StartedAt: time.Now(), Status: "ready", Capacity: 1}); err != nil {
		t.Fatal(err)
	}
	return w
}

func testImportService(t *testing.T) (*gorm.DB, *training.Service) {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, e := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(e)
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
	pool, e := db.DB()
	must(e)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })
	must(db.AutoMigrate(model.Models...))
	org := model.Organization{Name: "样例", Code: "one"}
	must(db.Create(&org).Error)
	ctx := tenant.WithOrganization(t.Context(), org.ID)
	scoped := tenant.DB(db, ctx)
	q := repositories.Use(scoped)
	actor := model.User{Username: "editor"}
	must(q.User.Create(&actor))
	role := model.Role{RoleType: enums.RoleTypeOrgAdmin}
	must(q.Role.Create(&role))
	must(q.UserRole.Create(&model.UserRole{UserID: actor.ID, RoleID: role.ID}))
	testWorker(t, db)
	return db, training.New(scoped, actor.ID)
}

type remoteTest struct {
	t                          *testing.T
	router                     *gin.Engine
	token, worker, lease, base string
}

func (r *remoteTest) call(method, path, id string, body any, status int, dest any) {
	r.t.Helper()
	data, ok := body.([]byte)
	if !ok {
		var e error
		data, e = json.Marshal(body)
		if e != nil {
			r.t.Fatal(e)
		}
	}
	req := httptest.NewRequest(method, agentapi.Prefix+r.base+path, bytes.NewReader(data))
	req.Header.Set("Authorization", "Bearer "+r.token)
	req.Header.Set(agentapi.WorkerHeader, r.worker)
	req.Header.Set(agentapi.LeaseHeader, r.lease)
	req.Header.Set(agentapi.OperationHeader, id)
	req.Header.Set(agentapi.OriginHeader, base64.RawURLEncoding.EncodeToString([]byte("{}")))
	w := httptest.NewRecorder()
	r.router.ServeHTTP(w, req)
	if w.Code != status {
		r.t.Fatalf("%s returned %d, want %d: %.200s", path, w.Code, status, w.Body.String())
	}
	if dest == nil {
		return
	}
	if buf, ok := dest.(*[]byte); ok {
		*buf = w.Body.Bytes()
		return
	}
	var result struct{ Data json.RawMessage }
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || json.Unmarshal(result.Data, dest) != nil {
		r.t.Fatalf("unexpected response %s", w.Body.String())
	}
}

func TestImportReviewPublishLifecycle(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, svc := testImportService(t)
	scoped, q := svc.DB, svc.Q
	ctx := scoped.Statement.Context
	cfg := &config.Config{
		AppEnv:  "test",
		Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
		Agent:   config.AgentConfig{Token: uuid.NewString()},
	}
	config.SetCurrent(cfg)
	file := paperimport.File{
		Name: paperimport.PastedName,
		Data: []byte(strings.Repeat("x", 12000) + "2. test"),
	}
	key := uuid.NewString()
	id, e := svc.SubmitPaperImport(key, file)
	must(e)
	same, e := svc.SubmitPaperImport(key, file)
	must(e)
	if id != same {
		t.Fatal("duplicated")
	}
	if _, e = svc.SubmitPaperImport(uuid.NewString(), file, file); e == nil {
		t.Fatal("duplicate input accepted")
	}
	if _, e = training.New(scoped, uuid.NewString()).PaperImport(id); e == nil {
		t.Fatal("other editor read draft")
	}
	foreign := training.New(
		tenant.DB(db, tenant.WithOrganization(ctx, tenant.ID(scoped)+1)),
		svc.User,
	)
	if _, e = foreign.PaperImportFile(id, "1"); e == nil {
		t.Fatal("other tenant read source")
	}
	if _, e = svc.PaperImportFile(id, "answer"); e == nil {
		t.Fatal("accepted a non-numeric material key")
	}
	untouched, e := svc.PaperImport(id)
	must(e)
	if untouched.Status != "queued" {
		t.Fatal("unexpected initial task state")
	}

	api := remoteTest{t: t, router: gin.New(), worker: uuid.NewString()}
	Routes(api.router)
	wInfo := agentapi.Worker{
		ID:           api.worker,
		Agents:       []agentapi.Key{paperimport.Key},
		Capabilities: []string{"text"},
		Capacity:     1,
		Status:       "ready",
		StartedAt:    time.Now(),
	}
	api.call("POST", "/workers/register", "", wInfo, 401, nil)
	api.token = cfg.Agent.Token
	api.call("POST", "/workers/register", "", wInfo, 200, nil)
	api.call("POST", "/workers/heartbeat", "", wInfo, 200, nil)
	claim := uuid.NewString()
	var lease, againLease agentapi.Task
	api.call("POST", "/tasks/claim", claim, nil, 200, &lease)
	api.call("POST", "/tasks/claim", claim, nil, 200, &againLease)
	if lease.ID == 0 || lease.LeaseToken == "" || lease.LeaseToken != againLease.LeaseToken {
		t.Fatal("lost claim")
	}
	api.base = "/tasks/" + strconv.FormatUint(lease.ID, 10)
	api.lease = uuid.NewString()
	api.call("GET", "/inputs/1", "", nil, 409, nil)
	api.lease = lease.LeaseToken
	impostor := api
	impostor.worker = uuid.NewString()
	impostor.call("GET", "/checkpoint", "", nil, 409, nil)
	api.call("POST", "/renew", "", nil, 200, nil)
	var original []byte
	api.call("GET", "/inputs/1", "", nil, 200, &original)
	if !bytes.Equal(original, file.Data) {
		t.Fatal("incorrect input")
	}
	reserve := uuid.NewString()
	usage := agentapi.Usage{Reservation: reserve, Input: 17, Output: 7}
	for range 2 {
		api.call("POST", "/usage/reserve", reserve, agentapi.Reserve{Model: "fake"}, 200, nil)
		api.call("POST", "/usage/report", agentapi.ReportID(reserve), usage, 200, nil)
	}
	run, e := q.AITaskRun.First()
	must(e)
	if run.ModelCalls != 1 || run.InputTokens != 17 || run.OutputTokens != 7 {
		t.Fatal("duplicate accounting")
	}
	var buf bytes.Buffer
	must(png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 16, 12))))
	var receipt agentapi.Receipt
	api.call("PUT", "/assets/figure.png", "", buf.Bytes(), 200, &receipt)
	api.call("PUT", "/assets/discard.png", "", buf.Bytes(), 200, nil)
	pic := questioncontent.Document(
		`{"schemaVersion":1,"doc":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"inlineImage","attrs":{"assetId":"` + receipt.Asset + `","alt":"原卷图表"}}]}]}}`,
	)
	batch := paperimport.Batch{
		Progress: paperimport.PaperImportProgress{PagesRead: 2, TotalPages: 2},
		Blocks: []paperimport.PaperSourceBlock{
			{ID: 1, MaterialKey: "1"},
			{ID: 2, MaterialKey: "1"},
		},
		Draft: &paperimport.PaperImportDraft{Title: "试题"},
	}
	for i := 1; i <= 2; i++ {
		question := paperimport.Question{
			Kind: "single_choice",
			Stem: questioncontent.FromText("选择" + strconv.Itoa(i)),
			Options: []paperimport.Choice{
				{ID: 1, Content: questioncontent.FromText("甲")},
				{ID: 2, Content: pic},
			},
			AnswerKey: paperimport.AnswerKey{OptionIDs: []uint64{2}},
		}
		batch.Draft.Items = append(
			batch.Draft.Items,
			paperimport.PaperImportItem{
				Key:           uuid.NewString(),
				Label:         strconv.Itoa(i),
				Sources:       []int{i},
				AnswerSources: []int{i},
				Question:      question,
				Points:        float64(i-1) * 5,
			},
		)
	}
	payload, e := json.Marshal(batch)
	must(e)
	cmd := agentapi.Commit{Payload: payload, Checkpoint: json.RawMessage(`{"pages":2}`)}
	// A rejected result must roll back its checkpoint as well.
	badBatch := batch
	badBatch.Blocks = slices.Clone(batch.Blocks)
	badBatch.Blocks[0].MaterialKey = "2"
	invalid, e := json.Marshal(badBatch)
	must(e)
	api.call(
		"POST",
		"/commit",
		uuid.NewString(),
		agentapi.Commit{Payload: invalid, Checkpoint: cmd.Checkpoint},
		400,
		nil,
	)
	commit := uuid.NewString()
	for range 2 {
		api.call("POST", "/commit", commit, cmd, 200, nil)
	}
	api.call("POST", "/commit", uuid.NewString(), cmd, 400, nil)
	api.call("POST", "/commit", commit, agentapi.Commit{Diagnostic: "changed"}, 400, nil)
	var cp agentapi.Checkpoint
	api.call("GET", "/checkpoint", "", nil, 200, &cp)
	if cp.Revision != 1 || !bytes.Contains(cp.State, []byte("pages")) {
		t.Fatal("missing checkpoint")
	}
	finish := uuid.NewString()
	for range 2 {
		api.call("POST", "/finish", finish, agentapi.Finish{Status: "succeeded"}, 200, nil)
	}
	api.call("POST", "/finish", uuid.NewString(), agentapi.Finish{Status: "failed"}, 409, nil)
	detail, e := svc.PaperImport(id)
	must(e)
	if detail.Status != "review" || detail.Revision != 1 ||
		detail.ItemCount != 2 || detail.TotalPoints != 6 || !detail.Draft.Items[0].DefaultPoints ||
		detail.MatchedCount != 2 ||
		detail.PendingCount != 0 {
		t.Fatalf("bad handoff %#v", detail.PaperImportSummary)
	}
	if detail.Progress.PagesRead != 2 || detail.Progress.TotalPages != 2 ||
		detail.Blocks[1].MaterialKey != detail.Materials[0].Key || !detail.Materials[0].Pasted {
		t.Fatal("missing progress or source")
	}
	page := dto.PageQuery{Page: 1, PageSize: 10}
	history, e := svc.PaperImports(page, file.Name, "review", 0)
	must(e)
	if history.Total != 1 || history.Items[0].ID != id || history.Items[0].ItemCount != 2 {
		t.Fatal("history lookup by source failed")
	}
	if len(history.Items[0].Progress.Events) != 0 {
		t.Fatal("history loaded full timeline")
	}
	snapshot, e := svc.PaperImports(page, "", "", id)
	must(e)
	events := snapshot.Items[0].Progress.Events
	if len(events) < 3 || events[len(events)-1].Text != "已匹配 2 道答案" ||
		events[len(events)-1].At.IsZero() {
		t.Fatalf("missing persisted events: %+v", events)
	}
	if n, err := q.Question.Count(); err != nil || n != 0 {
		t.Fatal("draft wrote to the question bank")
	}
	refs := training.PaperAssetRefs(detail.Draft, true)
	images, e := renders.ImportImages(scoped, svc.User, id, refs)
	must(e)
	if len(images) != 1 {
		t.Fatal("draft PNG missing")
	}
	if _, e = renders.ImportImages(scoped, uuid.NewString(), id, refs); e == nil {
		t.Fatal("unauthorized draft")
	}
	bad := detail.Draft
	bad.Items = slices.Clone(bad.Items)
	bad.Items[0].Question.Stem = questioncontent.Document(
		strings.ReplaceAll(
			string(detail.Draft.Items[0].Question.Options[1].Content),
			refs[0],
			uuid.NewString(),
		),
	)
	if _, e = svc.SavePaperImport(id, 1, bad, nil); e == nil {
		t.Fatal("unowned image accepted")
	}
	extra := detail.Draft
	extra.Items = append(slices.Clone(extra.Items), dto.PaperImportItem{Key: uuid.NewString()})
	if _, e = svc.SavePaperImport(id, 1, extra, nil); e == nil {
		t.Fatal("accepted a new question during review")
	}
	updated, e := svc.SavePaperImport(id, 1, detail.Draft, nil)
	must(e)
	if _, e = svc.SavePaperImport(id, 1, detail.Draft, nil); e == nil {
		t.Fatal("stale draft accepted")
	}
	w, e := q.AIWorkspace.First()
	must(e)
	if !w.ExpiresAt.Equal(updated.ExpiresAt) {
		t.Fatal("expiry mismatch")
	}
	if _, e = svc.PublishPaperImport(id, 1); e == nil {
		t.Fatal("published stale revision")
	}
	// Exercise the full rollback boundary, including adopted ownership, the
	// permanent attachment, question bank and paper records in the transaction.
	must(
		db.Exec(
			"CREATE TRIGGER fail_asset BEFORE INSERT ON question_asset BEGIN SELECT RAISE(ABORT, 'injected'); END",
		).Error,
	)
	if _, e = svc.PublishPaperImport(id, 2); e == nil {
		t.Fatal("partial publish succeeded")
	}
	must(db.Exec("DROP TRIGGER fail_asset").Error)
	num, e := q.Paper.Count()
	must(e)
	if num != 0 {
		t.Fatal("paper survived rollback")
	}
	num, e = q.Question.Count()
	must(e)
	if num != 0 {
		t.Fatal("question survived rollback")
	}
	images, e = renders.ImportImages(scoped, svc.User, id, refs)
	must(e)
	if len(images) != 1 {
		t.Fatal("asset lost on rollback")
	}
	paper, e := svc.PublishPaperImport(id, 2)
	must(e)
	again, e := svc.PublishPaperImport(id, 2)
	must(e)
	if again != paper {
		t.Fatal("double publish")
	}
	must(aitask.Cleanup(t.Context(), db))
	w, e = q.AIWorkspace.First()
	must(e)
	if w.Status != "deleted" {
		t.Fatal("workspace retained")
	}
	n, e := q.Attachment.Count()
	must(e)
	if n != 2 {
		t.Fatalf("expected original and adopted PNG, got %d", n)
	}
	if _, e = svc.PaperImportFile(id, "1"); e != nil {
		t.Fatal(e)
	}
	visible, e := svc.Paper(paper, false)
	must(e)
	fixed := enums.ExamRuleTypeFixedPaper
	rule := dto.ExamRuleInput{RuleType: &fixed, Config: dto.ExamRuleConfig{PaperID: paper}}
	legacy, e := svc.CheckExamRule(rule)
	must(e)
	rule.AIGrading = true
	ai, e := svc.CheckExamRule(rule)
	must(e)
	if !visible.Items[0].DefaultPoints || visible.Items[1].DefaultPoints ||
		legacy.TotalScore != 6 ||
		ai.TotalScore != 5 ||
		ai.UnscoredCount != 1 {
		t.Fatal("imported points", legacy, ai)
	}
	pdf, e := training.RenderPaperPDFContext(ctx, visible, false)
	must(e)
	if !bytes.Contains(pdf, []byte("/Image")) {
		t.Fatal("print lost original image")
	}
	body, e := renders.QuestionView(ctx, visible)
	must(e)
	if !bytes.Contains(body, []byte("data:image/png;base64,")) ||
		bytes.Contains(body, []byte("optionIds")) ||
		bytes.Contains(body, []byte(refs[0])) {
		t.Fatal("learner rendering lost image or leaked private data")
	}
	actual, e := svc.Paper(paper, true)
	must(e)
	if actual.CategoryID != nil || len(actual.Items) != 2 {
		t.Fatal("incorrect publication")
	}
	pick, e := svc.ExamPaperOptions(page, detail.Draft.Title)
	must(e)
	if len(pick.Items) != 1 || pick.Items[0].ID != paper {
		t.Fatal("paper missing from exam picker")
	}
	first := actual.Items[0]
	if len(first.AnswerKey.OptionIDs) != 1 || first.AnswerKey.OptionIDs[0] != first.Options[1].ID {
		t.Fatal("incorrect answer mapping")
	}
	p := q.PaperImport
	_, e = p.Where(p.ID.Eq(id)).UpdateSimple(p.ExpiresAt.Value(time.Now().Add(-time.Hour)))
	must(e)
	if _, e = svc.PaperImportFile(id, "1"); e == nil {
		t.Fatal("expired source accessible")
	}
	must(task.CleanupPapers(t.Context(), db))
	must(task.CleanupPapers(t.Context(), db))
	n, e = q.Attachment.Count()
	must(e)
	if n != 1 {
		t.Fatal("wrong assets after expiry", n)
	}
	stillVisible, e := renders.QuestionView(ctx, visible)
	must(e)
	if !bytes.Contains(stillVisible, []byte("data:image/png;base64,")) {
		t.Fatal("expired business record removed adopted figure")
	}
	after, e := p.Where(p.ID.Eq(id)).First()
	must(e)
	if after.Status != "published" || after.PaperID != paper || after.CleanedAt == nil ||
		after.Draft != "{}" {
		t.Fatalf("invalid history after expiration %v", after.ID)
	}
}

func TestPartialInputRecovery(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, svc := testImportService(t)
	config.SetCurrent(&config.Config{
		AppEnv:  "test",
		Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
	})
	id, e := svc.SubmitPaperImport(uuid.NewString(),
		paperimport.File{Name: "unavailable.pdf", Data: []byte("%PDF-1.4")},
		paperimport.File{Name: paperimport.PastedName, Data: []byte("1. 题面")},
	)
	must(e)
	q := svc.Q
	a := q.Attachment
	file, e := a.Where(a.Name.Eq("unavailable.pdf")).First()
	must(e)
	loc := storage.Location{Provider: file.StorageType, ObjectKey: file.ObjectKey}
	must(loc.Delete(t.Context()))
	claim := func() *aitask.Runtime {
		worker := testWorker(t, db)
		task, e := registry.Claim(db, worker.ID, uuid.NewString())
		must(e)
		rt, e := registry.Resolve(db, task.ID, worker.ID, task.LeaseToken)
		must(e)
		return rt
	}
	rt := claim()
	src, _, e := rt.Open(t.Context(), "inputs/1")
	if e == nil {
		src.Close()
		t.Fatal("missing input could be opened")
	}
	payload, e := json.Marshal(
		paperimport.Batch{Progress: paperimport.PaperImportProgress{CanIgnoreUnreadable: true}},
	)
	must(e)
	_, e = rt.Apply(uuid.NewString(), agentapi.Commit{Payload: payload})
	must(e)
	_, e = rt.Apply(
		uuid.NewString(),
		agentapi.Finish{Status: "failed", Message: file.Name + " 无法读取"},
	)
	must(e)
	failed, e := svc.PaperImport(id)
	must(e)
	if failed.Status != "failed" || !failed.Progress.CanIgnoreUnreadable ||
		!strings.Contains(failed.Error, file.Name) {
		t.Fatalf("expected an explicit choice for unreadable input: %+v", failed.Progress)
	}
	must(db.Model(&model.AIWorker{}).Where("status = ?", "ready").Update("status", "stopped").Error)
	if svc.RetryPaperImport(id, true) == nil {
		t.Fatal("retried without a compatible worker")
	}
	testWorker(t, db)
	must(svc.RetryPaperImport(id, true))
	must(svc.RetryPaperImport(id, true))
	queued, e := svc.PaperImport(id)
	must(e)
	if queued.Status != "queued" || queued.Progress.CanIgnoreUnreadable || queued.Error != "" {
		t.Fatal("stale failure on retry")
	}
	if len(queued.Progress.Events) != 1 || queued.Progress.Events[0].Kind != "retry" {
		t.Fatalf("expected one retry event, got %+v", queued.Progress.Events)
	}
	taskRow, e := q.AITask.First()
	must(e)
	var request struct{ IgnoreUnreadable bool }
	must(json.Unmarshal([]byte(taskRow.Input), &request))
	if !request.IgnoreUnreadable || taskRow.Status != "queued" || taskRow.Attempt != 1 {
		t.Fatal("retry did not resume the original task")
	}
	_, e = claim().Apply(uuid.NewString(), agentapi.Finish{Status: "failed", Message: "模型不可用"})
	must(e)
	if e = svc.RetryPaperImport(id, true); e == nil {
		t.Fatal("read failure option was available for a model failure")
	}
	if n, err := q.AITask.Count(); err != nil || n != 1 {
		t.Fatal("retry created duplicate task")
	}
}

func TestPaperWorkerAdmission(t *testing.T) {
	db, svc := testImportService(t)
	config.SetCurrent(
		&config.Config{
			AppEnv:  "test",
			Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
		},
	)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(db.Model(&model.AIWorker{}).Where("status = ?", "ready").Update("status", "stopped").Error)
	key := uuid.NewString()
	plain := paperimport.File{Name: "plain.docx", Data: wordFixture(t, "<w:p><w:t>试题</w:t></w:p>")}
	rich := paperimport.File{Name: "table.docx", Data: wordFixture(t, "<w:tbl/>")}
	pdf := paperimport.File{Name: "one.pdf", Data: []byte("%PDF-1.7")}
	w := aitask.Worker{
		ID:           uuid.NewString(),
		Capabilities: []string{"text", "pdf"},
		Registry:     aitask.Registry{training.PaperAgentKey: training.PaperTask()},
	}
	info := model.AIWorker{StartedAt: time.Now(), Status: "degraded", Capacity: 1, RunningCount: 1}
	must(w.Report(db, info))
	second := w
	second.ID = uuid.NewString()
	second.Capabilities = []string{"docx"}
	must(second.Report(db, info))
	if _, err := svc.SubmitPaperImport(key, rich, pdf); err == nil {
		t.Fatal("combined incompatible workers")
	}
	if n, err := svc.Q.Attachment.Count(); err != nil || n != 0 {
		t.Fatal("staged rejected input")
	}
	id, err := svc.SubmitPaperImport(key, plain, pdf)
	must(err)
	check := func(wait bool) {
		t.Helper()
		row, err := svc.PaperImport(id)
		must(err)
		if row.Progress.WaitingForWorker != wait {
			t.Fatal("incorrect availability", wait)
		}
	}
	check(false)
	must(
		db.Model(&model.AIWorker{}).
			Where("id = ?", w.ID).
			Update("heartbeat_at", time.Now().Add(-time.Minute)).
			Error,
	)
	check(true)
	same, err := svc.SubmitPaperImport(key, plain, pdf)
	must(err)
	if same != id {
		t.Fatal("lost idempotency while offline")
	}
	if _, err = svc.SubmitPaperImport(uuid.NewString(), plain); err == nil {
		t.Fatal("accepted stale heartbeat")
	}
	a := svc.Q.AITask
	must(w.Report(db, info))
	check(false)
	row, err := a.First()
	must(err)
	if row.RequiredCapabilities != `["pdf","text"]` {
		t.Fatal(row.RequiredCapabilities)
	}
}

func wordFixture(t *testing.T, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	file, err := archive.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = file.Write([]byte(`<w:document xmlns:w="urn:word"><w:body>` + body +
		`</w:body></w:document>`)); err != nil {
		t.Fatal(err)
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
