package http

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/scorm"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/server/internal/task"
	cw "learnify/shared/courseware"
)

func TestScormLifecycle(t *testing.T) {
	f := newExamTestSetup(t)
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	disabled := NewRouter()
	old := config.Current()
	t.Cleanup(func() { config.SetCurrent(&old) })
	cfg := old
	cfg.AppEnv = "test"
	cfg.Storage.Local.Dir = t.TempDir()
	cfg.Scorm = config.ScormConfig{
		TokenKey:     base64.StdEncoding.EncodeToString(make([]byte, 32)),
		PlayerOrigin: "https://player.example",
		MaxUploadMB:  1,
		MaxExtractMB: 1,
		MaxFiles:     10,
		Workers:      1,
	}
	config.SetCurrent(&cfg)
	router := NewRouter()
	const root = "/api/v1/org/training/course-scorm-packages"
	const app = "https://app.example"
	request := func(handler http.Handler, method, path, token string, body *bytes.Buffer, content string, status int, out any) {
		t.Helper()
		if body == nil {
			body = new(bytes.Buffer)
		}
		req := httptest.NewRequest(method, path, body)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", content)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d %.180s", method, path, w.Code, status, w.Body.String())
		}
		if out != nil {
			check(json.Unmarshal(w.Body.Bytes(), &struct {
				Data any `json:"data"`
			}{Data: out}))
		}
	}
	request(disabled, "POST", root, f.token, nil, "", 404, nil)
	request(router, "POST", root, f.peerToken, nil, "", 403, nil)
	const courseware = "/api/v1/org/training/courseware"
	request(disabled, "GET", courseware, f.token, nil, "", 404, nil)
	request(router, "GET", courseware, f.peerToken, nil, "", 403, nil)
	request(router, "GET", courseware, f.token, nil, "", 200, nil)
	record := model.Courseware{
		CreatedBy: f.svc.User,
		Title:     "初始",
		Settings:  "{}",
		Content:   "{}",
		Status:    "ready",
	}
	check(f.svc.Q.Courseware.Create(&record))
	uri := fmt.Sprintf("%s/%d", courseware, record.ID)
	request(router, "POST", uri+"/rename", f.peerToken, nil, "", 403, nil)
	request(
		router,
		"POST",
		uri+"/rename",
		f.token,
		bytes.NewBufferString(`{"name":"演练"}`),
		"application/json",
		200,
		nil,
	)
	request(router, "DELETE", uri, f.peerToken, nil, "", 403, nil)
	request(router, "DELETE", uri, f.token, nil, "", 200, nil)
	upload := func() dto.ScormPackage {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		part, e := form.CreateFormFile("file", "互动课件.zip")
		check(e)
		z := zip.NewWriter(part)
		entry, e := z.Create("imsmanifest.xml")
		check(e)
		_, e = entry.Write(
			[]byte(
				`<manifest><metadata><schemaversion>2004 3rd Edition</schemaversion></metadata><organizations><organization identifier="org"><title>模拟课</title><item identifier="a" identifierref="r"><title>讲解</title></item><item identifier="b" identifierref="r"><title>考核</title></item></organization></organizations><resources><resource identifier="r" scormType="sco" href="index.html"/></resources></manifest>`,
			),
		)
		check(e)
		entry, e = z.Create("index.html")
		check(e)
		_, e = entry.Write([]byte("hello"))
		check(e)
		check(z.Close())
		check(form.Close())
		var pkg dto.ScormPackage
		request(router, "POST", root, f.token, &buf, form.FormDataContentType(), 200, &pkg)
		check(task.ProcessScorm(t.Context(), f.db))
		request(router, "GET", fmt.Sprintf("%s/%d", root, pkg.ID), f.token, nil, "", 200, &pkg)
		if pkg.Status != "ready" || len(pkg.Items) != 2 {
			t.Fatal(pkg)
		}
		return pkg
	}
	pkg := upload()
	info := fmt.Sprintf("%s/%d", root, pkg.ID)
	request(router, "GET", info, f.otherToken, nil, "", 404, nil)
	request(
		router,
		"POST",
		info+"/preview",
		f.token,
		bytes.NewBufferString(`{"origin":"https://player.example"}`),
		"application/json",
		400,
		nil,
	)
	preview, e := f.svc.LaunchScorm(0, 0, pkg.ID, "", app)
	check(e)
	request(router, "GET", preview.URL+"files/index.html", "", nil, "", 200, nil)
	request(
		router,
		"GET",
		strings.Replace(preview.URL, "player.", "app.", 1)+"files/index.html",
		"",
		nil,
		"",
		404,
		nil,
	)
	request(router, "GET", cfg.Scorm.PlayerOrigin+"/api/v1/system/health", "", nil, "", 404, nil)
	request(router, "GET", preview.URL+"files/../index.html", "", nil, "", 404, nil)
	in := dto.CourseDraftInput{
		Title:      "培训",
		Summary:    "自测",
		Sequential: true,
		Lessons: []dto.CourseLessonInput{
			{
				Title:          "第一章",
				Kind:           enums.LessonKindScorm,
				ScormPackageID: pkg.ID,
				ScormRule:      "passed",
			},
			{Title: "第二章", Kind: enums.LessonKindText, Content: "内容"},
		},
	}
	single := in
	single.Standalone = true
	if _, err := f.svc.SaveCourseDraft(0, single, nil, nil); err == nil {
		t.Fatal("accepted mixed standalone course")
	}
	single.Lessons = single.Lessons[:1]
	single.Lessons = append([]dto.CourseLessonInput(nil), single.Lessons...)
	single.Lessons[0].ScormPackageID = upload().ID
	solo, err := f.svc.SaveCourseDraft(0, single, nil, nil)
	check(err)
	if !solo.Standalone || solo.Sequential {
		t.Fatal("standalone settings")
	}
	draft, e := f.svc.SaveCourseDraft(0, in, nil, nil)
	check(e)
	check(f.svc.PublishCourse(draft.CourseID, draft.UpdatedAt))
	id, e := f.svc.JoinCourse(draft.CourseID)
	check(e)
	ch := draft.Lessons[0].ID
	next := draft.Lessons[1].ID
	check(f.svc.OpenChapter(id, ch))
	if _, e = f.svc.StudyChapter(id, ch, dto.StudyInput{Complete: true}); e == nil {
		t.Fatal("manual completion")
	}
	if e = f.svc.OpenChapter(id, next); e == nil {
		t.Fatal("sequence bypassed")
	}
	launch := func(item string) dto.ScormLaunch {
		l, e := f.svc.LaunchScorm(id, ch, pkg.ID, item, app)
		check(e)
		return l
	}
	save := func(l dto.ScormLaunch, success string) (dto.StudyResult, error) {
		return f.svc.SaveScorm(
			id,
			ch,
			dto.ScormSave{
				Session:  l.Session,
				Revision: l.Revision,
				Data: json.RawMessage(
					`{"cmi":{"completion_status":"completed","location":"3","suspend_data":"abc","score":{"raw":"84"},"success_status":"` + success + `"}}`,
				),
			},
		)
	}
	if _, e = save(preview, "passed"); e == nil {
		t.Fatal("preview saved")
	}
	a := launch("a")
	// A fresh process serves the file and issues a new credential for the original process to save with.
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestScormReplica$")
	cmd.Env = append(
		os.Environ(),
		"TEST_SCORM_URL="+a.URL,
		"TEST_SCORM_DIR="+cfg.Storage.Local.Dir,
		"TEST_SCORM_KEY="+cfg.Scorm.TokenKey,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("replica: %v %s", err, out)
	}
	credential, err := os.ReadFile(filepath.Join(cfg.Storage.Local.Dir, "replica.token"))
	check(err)
	a.Session = string(credential)
	res, e := save(a, "unknown")
	check(e)
	if res.CompletedAt != nil {
		t.Fatal("first item alone completed chapter")
	}
	_, e = f.svc.SaveScorm(id, ch, dto.ScormSave{
		Session: a.Session, Revision: a.Revision,
		Data: json.RawMessage(
			`{"cmi": {"score": {"raw": "84"}, "success_status": "unknown", "suspend_data": "abc", "location": "3", "completion_status": "completed"}}`,
		),
	})
	if e != nil {
		t.Fatalf("retry of committed progress failed: %v", e)
	}
	if _, e = save(a, "passed"); e == nil {
		t.Fatal("stale revision accepted")
	}
	resumed := launch("")
	if resumed.Item != "a" || !strings.Contains(string(resumed.Data), "abc") {
		t.Fatal("resume failed")
	}
	res, e = save(launch("b"), "failed")
	check(e)
	if res.CompletedAt != nil {
		t.Fatal("failed test unlocked chapter")
	}
	final := launch("b")
	res, e = save(final, "passed")
	check(e)
	if res.CompletedAt == nil || !launch("b").Review {
		t.Fatal("not completed")
	}
	replay, e := save(final, "passed")
	check(e)
	if replay.CompletedAt == nil || !replay.CompletedAt.Equal(*res.CompletedAt) {
		t.Fatalf("completion retry lost its result: %+v", replay)
	}
	check(f.svc.OpenChapter(id, next))
	if _, e = save(launch("a"), "failed"); e == nil {
		t.Fatal("review overwrote progress")
	}
	second := upload()
	edit, e := f.svc.EditableCourse(draft.CourseID)
	check(e)
	in.BaseUpdatedAt = edit.UpdatedAt
	in.Lessons[0].ID = ch
	in.Lessons[1].ID = next
	in.Lessons[0].ScormPackageID = second.ID
	changed, e := f.svc.SaveCourseDraft(draft.CourseID, in, nil, nil)
	check(e)
	check(f.svc.PublishCourse(draft.CourseID, changed.UpdatedAt))
	final.Revision++
	if _, e = save(final, "passed"); e == nil {
		t.Fatal("old package updated new chapter")
	}
	fresh, e := f.svc.LaunchScorm(id, ch, second.ID, "", app)
	check(e)
	if !fresh.Review || len(fresh.Data) > 0 {
		t.Fatal("replacement inherited old resume data")
	}
	rows, e := f.svc.EnrollmentDetail(id)
	check(e)
	if len(rows[0].ScormResults) != 2 || !rows[0].ScormResults[0].Previous {
		t.Fatal("missing old results")
	}
	p := f.svc.Q.CourseScormPackage
	_, e = p.Where(p.ID.In(pkg.ID, second.ID)).
		UpdateColumn(p.UpdatedAt, time.Now().Add(-48*time.Hour))
	check(e)
	check(training.CleanupScorm(t.Context(), f.db))
	if _, _, e = f.svc.ScormFile(pkg.ID); e == nil {
		t.Fatal("orphan package retained")
	}
	_, _, e = f.svc.ScormFile(second.ID)
	check(e)
}

func TestScormReplica(t *testing.T) {
	url := os.Getenv("TEST_SCORM_URL")
	if url == "" {
		t.Skip("subprocess of TestScormLifecycle")
	}
	cfg := config.Config{AppEnv: "test"}
	cfg.Scorm.PlayerOrigin = "https://player.example"
	cfg.Scorm.TokenKey = os.Getenv("TEST_SCORM_KEY")
	cfg.Storage.Local.Dir = os.Getenv("TEST_SCORM_DIR")
	config.SetCurrent(&cfg)
	player := scorm.WithPlayer(http.NotFoundHandler(), cfg.Scorm.PlayerOrigin)
	w := httptest.NewRecorder()
	player.ServeHTTP(w, httptest.NewRequest("GET", url+"files/index.html", nil))
	if w.Code != 200 || w.Body.String() != "hello" {
		t.Fatalf("resource status %d", w.Code)
	}
	token := strings.TrimSuffix(strings.TrimPrefix(url, cfg.Scorm.PlayerOrigin+"/play/"), "/")
	session, ok := scorm.Lookup(token)
	if !ok {
		t.Fatal("replica could not read session")
	}
	renewed, err := scorm.Start(session)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.Storage.Local.Dir, "replica.token"), []byte(renewed), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestCoursewareLegacyPendingEdit(t *testing.T) {
	f := newExamTestSetup(t)
	c := sampleCourseware()
	c.Verification = &cw.Verification{Steps: 1}
	data, _ := json.Marshal(c)
	row := model.Courseware{
		Title:     c.Title,
		CreatedBy: f.svc.User,
		Settings:  "{}",
		Content:   string(data),
		Revision:  1,
		Status:    "review",
	}
	if err := f.svc.Q.Courseware.Create(&row); err != nil {
		t.Fatal(err)
	}
	first := model.CoursewareTurn{CoursewareID: row.ID, Revision: 1, Content: string(data)}
	if err := f.svc.Q.CoursewareTurn.Create(&first); err != nil {
		t.Fatal(err)
	}
	c.Title = "新标题"
	data, _ = json.Marshal(c)
	draft := model.CoursewareTurn{CoursewareID: row.ID, Content: string(data), Prompt: "换个标题"}
	if err := f.svc.Q.CoursewareTurn.Create(&draft); err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.Courseware(row.ID)
	if err != nil || got.Status != "ready" || got.DraftID != draft.ID || got.Revision != 1 ||
		len(got.Turns) != 2 {
		t.Fatal(err, got)
	}
	if _, err = f.svc.PreviewCourseware(row.ID, 0, draft.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.svc.PreviewCourseware(row.ID, 0, first.ID); err == nil {
		t.Fatal("stale draft")
	}
	other := training.New(f.svc.DB, "11111111-1111-4111-8111-111111111111")
	if _, err = other.Snapshot(row.ID, 1); err == nil {
		t.Fatal("another author accessed snapshot")
	}
	if _, err = other.PreviewCourseware(row.ID, 0, draft.ID); err == nil {
		t.Fatal("another author accessed draft")
	}
}

func sampleCourseware() cw.Content {
	return cw.Content{
		Version: cw.Version,
		Title:   "培训",
		HTML:    `<button data-action="done">完成</button>`,
		CSS:     "button{border-radius:8px}",
		JS:      `document.querySelector('button').onclick=()=>lesson.finish(100)`,
		Steps:   []string{"done"}, Passing: 80,
	}
}

func TestCoursewareConversation(t *testing.T) {
	f := newExamTestSetup(t)
	data, err := json.Marshal(sampleCourseware())
	if err != nil {
		t.Fatal(err)
	}
	row := model.Courseware{
		Title:     "原始",
		CreatedBy: f.svc.User,
		Settings:  "{}",
		Content:   string(data),
		Revision:  1,
		Status:    "ready",
	}
	if err := f.svc.Q.Courseware.Create(&row); err != nil {
		t.Fatal(err)
	}
	const step = "完成课件试学"
	turn := model.CoursewareTurn{
		CoursewareID: row.ID,
		Prompt:       "帮我分析",
		Activities:   `["完成课件试学"]`,
		Reply:        "调整顺序",
		Files:        `["讲义.txt"]`,
	}
	if err := f.svc.Q.CoursewareTurn.Create(&turn); err != nil {
		t.Fatal(err)
	}
	other := training.New(f.svc.DB, "11111111-1111-4111-8111-111111111111")
	if other.RenameCourseware(row.ID, "他人改名") == nil || other.DeleteCourseware(row.ID) == nil {
		t.Fatal("another author changed the project")
	}
	if e := f.svc.RenameCourseware(row.ID, "拿铁实验"); e != nil {
		t.Fatal(e)
	}
	if rows, e := other.Coursewares(0); e != nil || len(rows) > 0 {
		t.Fatal("cross-author history", e)
	}
	if rows, e := f.svc.Coursewares(0); e != nil || len(rows) != 1 {
		t.Fatal("history", e)
	}
	got, e := f.svc.Courseware(row.ID)
	if e != nil || got.Title != "拿铁实验" || len(got.Turns) != 1 ||
		got.Turns[0].Activities[0] != step ||
		got.Turns[0].Files[0] != "讲义.txt" ||
		got.Turns[0].CreatedAt.IsZero() {
		t.Fatal(got, e)
	}
	if e = f.svc.DeleteCourseware(row.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.svc.Courseware(row.ID); e == nil {
		t.Fatal("record still exists")
	}
}

func TestLegacyCoursewareKeptReadOnly(t *testing.T) {
	f := newExamTestSetup(t)
	row := model.Courseware{
		Title:     "旧版",
		CreatedBy: f.svc.User,
		Settings:  "{}",
		Content:   `{"version":4,"scenes":[]}`,
		Revision:  1,
		Status:    "ready",
	}
	if err := f.svc.Q.Courseware.Create(&row); err != nil {
		t.Fatal(err)
	}
	turn := model.CoursewareTurn{
		CoursewareID: row.ID,
		Revision:     1,
		Content:      row.Content,
		Prompt:       "补充案例",
		Reply:        "已完成",
		Focus:        "课前须知",
	}
	if err := f.svc.Q.CoursewareTurn.Create(&turn); err != nil {
		t.Fatal(err)
	}
	view, err := f.svc.Courseware(row.ID)
	if err != nil || !view.Legacy || len(view.Turns) != 1 || view.Turns[0].Reply != "已完成" {
		t.Fatal(view, err)
	}
	if _, err = f.svc.PreviewCourseware(row.ID, 1, 0); err == nil {
		t.Fatal("unexpected legacy preview")
	}
	if err = f.svc.ChatCourseware(row.ID, 1, "生成", "", nil, 0, nil); err == nil {
		t.Fatal("legacy draft accepted")
	}
}

func TestCoursewareOutlineDraftAndTrial(t *testing.T) {
	s := newExamTestSetup(t).svc
	row := model.Courseware{
		CreatedBy: s.User,
		Settings:  "{}",
		Content:   "{}",
		Status:    "running",
		AITaskID:  1,
	}
	if err := s.Q.Courseware.Create(&row); err != nil {
		t.Fatal(err)
	}
	finish := func(in cw.Input, u cw.Update) training.CoursewareView {
		t.Helper()
		data, _ := json.Marshal(in)
		result, _ := json.Marshal(u)
		task := model.AITask{
			ID:        row.AITaskID,
			CreatedBy: s.User,
			Input:     string(data),
			Result:    string(result),
			Status:    "succeeded",
		}
		if _, err := training.CoursewareTask().Project(s.DB, &task, aitask.Outcome{}); err != nil {
			t.Fatal(err)
		}
		got, err := s.Courseware(row.ID)
		if err != nil || got.Status != "ready" {
			t.Fatal(err, got)
		}
		return got
	}
	v := finish(
		cw.Input{Settings: cw.Settings{Prompt: "先讨论提纲"}},
		cw.Update{Intent: cw.Outline, Reply: "第一版提纲"},
	)
	if v.Revision != 0 || len(v.Turns) != 1 || v.Turns[0].Intent != cw.Outline ||
		v.Turns[0].ID == 0 {
		t.Fatal(v)
	}
	if _, err := s.PackCourseware(row.ID, 0); err == nil {
		t.Fatal("exported an outline")
	}
	v2 := finish(cw.Input{Instruction: "修改提纲"}, cw.Update{Intent: cw.Outline, Reply: "修改后提纲"})
	if v2.Revision != 0 || len(v2.Turns) != 2 {
		t.Fatal(v2)
	}
	if err := s.ChatCourseware(row.ID, 0, "确认", "", nil, v.Turns[0].ID, nil); err == nil ||
		!strings.Contains(err.Error(), "对话已更新") {
		t.Fatal("stale outline", err)
	}
	answer := finish(
		cw.Input{Instruction: "这部分有多长？"},
		cw.Update{Intent: cw.Answer, Reply: "约五分钟"},
	)
	if answer.Turns[1].ID != v2.Turns[1].ID || answer.Revision != 0 {
		t.Fatal(answer)
	}
	draft := sampleCourseware()
	draft.Verification = &cw.Verification{Issue: "未提交完成状态", Detail: "private trial diagnostic"}
	v = finish(
		cw.Input{Instruction: "确认"},
		cw.Update{Intent: cw.Generate, Content: &draft, Reply: "草稿已保存"},
	)
	if v.Revision != 0 || v.DraftID == 0 || v.DraftIssue != draft.Verification.Issue ||
		len(v.Turns) != 4 {
		t.Fatal(v)
	}
	if preview, err := s.PreviewCourseware(row.ID, 0, v.DraftID); err != nil ||
		strings.Contains(preview, draft.Verification.Detail) {
		t.Fatal("draft preview", err)
	}
	if _, err := s.PackCourseware(row.ID, 0); err == nil {
		t.Fatal("exported an unchecked draft")
	}
	verified := draft
	verified.Verification = &cw.Verification{Steps: 1}
	v = finish(
		cw.Input{Instruction: "试学", Course: &draft},
		cw.Update{Intent: cw.Verify, Content: &verified, Reply: "试学通过"},
	)
	if v.Issue != "" || v.Revision != 1 || len(v.Turns) != 5 || v.Turns[4].Revision != 1 ||
		v.DraftID != 0 {
		t.Fatal(v)
	}
	snapshot, err := s.Snapshot(row.ID, 1)
	if err != nil || !snapshot.Verified() || !snapshot.SameDraft(draft) {
		t.Fatal(snapshot, err)
	}
	in := cw.Input{Instruction: "改颜色", Course: &verified, Revision: 1, BaseRevision: 1}
	broken := draft
	broken.CSS = "button{color:red}"
	v = finish(in, cw.Update{Intent: cw.Generate, Content: &broken, Reply: "已保留草稿"})
	id := v.DraftID
	if v.Revision != 1 || id == 0 || v.Issue != "" {
		t.Fatal(v)
	}
	v = finish(
		cw.Input{Instruction: "怎么回事", Course: &broken, Revision: 1},
		cw.Update{Intent: cw.Answer, Reply: "说明原因"},
	)
	if v.DraftID != id || v.Revision != 1 {
		t.Fatal("discussion lost working draft")
	}
	b := broken
	b.Verification = verified.Verification
	v = finish(
		cw.Input{Instruction: "处理下", Course: &broken, Revision: 1},
		cw.Update{Intent: cw.Generate, Content: &b, Reply: "已完成"},
	)
	if v.DraftID != 0 || v.Revision != 2 {
		t.Fatal(v)
	}
	if _, err = s.PreviewCourseware(row.ID, 0, id); err == nil {
		t.Fatal("superseded draft")
	}
	in = cw.Input{Instruction: "帮我检查", Course: &b, Revision: 2, BaseRevision: 2}
	v = finish(in, cw.Update{Intent: cw.Verify, Content: &b, Reply: "试学通过"})
	if v.Revision != 2 || v.DraftID != 0 {
		t.Fatal("check created a version")
	}
	in.Instruction = "还是之前好"
	v = finish(in, cw.Update{Intent: cw.Restore, Restore: 1, Reply: "准备还原"})
	if v.Revision != 3 || v.DraftID != 0 {
		t.Fatal(v)
	}
	snapshot, err = s.Snapshot(row.ID, 3)
	if err != nil || !snapshot.Verified() || !snapshot.SameDraft(verified) {
		t.Fatal("inexact restore", err)
	}
	snapshot, err = s.Snapshot(row.ID, 2)
	if err != nil || !snapshot.SameDraft(b) {
		t.Fatal("history overwritten", err)
	}

}
