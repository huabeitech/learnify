package http

import (
	"context"
	"encoding/json"

	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type examTestSetup struct {
	db                                        *gorm.DB
	svc                                       *services.Scope
	input                                     dto.ExamInput
	token, peerToken, otherToken, graderToken string
	grader                                    *services.Scope
	call                                      func(method, path, token, body string, code int, data any)
}

func newExamTestSetup(t *testing.T) examTestSetup {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	check(err)
	conn, err := db.DB()
	check(err)
	t.Cleanup(func() { _ = conn.Close() })
	check(db.AutoMigrate(model.Models...))
	check(db.Create(&model.AIModelRate{Model: "*", InputRate: 100, OutputRate: 100}).Error)
	tenant.Register(db)
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
	config.SetCurrent(&config.Config{Auth: config.AuthConfig{SessionTTLHours: 1}})

	ctx := context.Background()
	const username, otherUsername, password = "exam-learner", "exam-other", "password123"
	org, err := services.OrganizationService.Create(ctx, "exam", "考试测试",
		dto.CreateUserRequest{Username: username, Password: password})
	check(err)
	login, err := services.AuthService.Login(
		ctx,
		username,
		password,
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	check(err)
	scoped := tenant.DB(db, tenant.WithOrganization(ctx, org.ID))
	svc := services.NewScope(scoped, login.User.ID)
	svc.ExamWindow = "63802c71-900e-4e43-8101-790e2b395c83"
	u := svc.Q.User
	owner, err := u.Where(u.ID.Eq(login.User.ID)).First()
	check(err)
	grader := model.User{Username: "exam-grader", PasswordHash: owner.PasswordHash}
	check(u.Create(&grader))
	role, err := svc.Q.Role.Where(svc.Q.Role.RoleType.Eq("org_admin")).First()
	check(err)
	check(svc.Q.UserRole.Create(&model.UserRole{UserID: grader.ID, RoleID: role.ID}))
	graded, err := services.AuthService.Login(
		ctx,
		grader.Username,
		password,
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	check(err)
	peer := model.User{Username: "exam-peer", PasswordHash: owner.PasswordHash}
	check(u.Create(&peer))
	peerLogin, err := services.AuthService.Login(
		ctx,
		peer.Username,
		password,
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	check(err)
	_, err = services.OrganizationService.Create(ctx, "other-exam", "其他组织",
		dto.CreateUserRequest{Username: otherUsername, Password: password})
	check(err)
	other, err := services.AuthService.Login(
		ctx,
		otherUsername,
		password,
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	check(err)

	check(services.QuestionService.Save(svc, []dto.Question{{
		Kind: qkind.QuestionKindSingleChoice, Stem: questioncontent.FromText("发布时题干"), Explanation: questioncontent.FromText("私有解析"),
		AnswerKey: dto.AnswerKey{
			OptionIDs: []uint64{1},
		}, Options: []dto.Choice{{Content: questioncontent.FromText("甲"), ClientID: 1}, {Content: questioncontent.FromText("乙")}},
	}}))
	start, end, duration, pass := time.Now().
		Add(-time.Minute),
		time.Now().
			Add(10*time.Minute),
		3600, 2
	rule := enums.ExamRuleTypeRandomRules
	input := dto.ExamInput{
		Title: "考核", StartAt: &start, EndAt: &end, DurationSeconds: &duration, PassScore: &pass,
		MaxAttempts: 2, Audience: dto.ExamAudience{Audience: dto.Audience{Users: []string{login.User.ID, peer.ID}}},
		Rule: dto.ExamRuleInput{
			RuleType: &rule,
			Config: dto.ExamRuleConfig{Groups: []dto.ExamRuleGroup{{
				ID: 1, QuestionKind: qkind.QuestionKindSingleChoice, QuestionCount: 1, PointsPerQuestion: 2,
			}}},
		},
	}
	router := NewRouter()
	call := func(method, path, token, body string, code int, data any) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Exam-Window", svc.ExamWindow)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var out struct {
			Code int             `json:"code"`
			Data json.RawMessage `json:"data"`
		}
		check(json.Unmarshal(rec.Body.Bytes(), &out))
		if rec.Code != httpx.HTTPStatus(code) || out.Code != code || out.Data == nil {
			t.Fatalf("%s %s returned %d: %s", method, path, rec.Code, rec.Body)
		}
		if data != nil {
			check(json.Unmarshal(out.Data, data))
		}
	}

	return examTestSetup{
		graderToken: graded.AccessToken,
		grader:      services.NewScope(scoped, grader.ID),
		db:          db,
		svc:         svc,
		input:       input,
		token:       login.AccessToken,
		peerToken:   peerLogin.AccessToken,
		otherToken:  other.AccessToken,
		call:        call,
	}
}

func TestLearnerExamAPI(t *testing.T) {
	setup := newExamTestSetup(t)
	svc, input, call := setup.svc, setup.input, setup.call
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const list = "/api/v1/org/exams"
	draft, err := services.ExamService.Save(svc, "", input)
	check(err)
	input.Publish = true
	id, err := services.ExamService.Save(svc, "", input)
	check(err)
	token, path := setup.token, list+"/"+id
	call(http.MethodGet, list, "", "", httpx.CodeUnauthorized, nil)
	call(http.MethodGet, list+"?page=0", token, "", httpx.CodeInvalidParam, nil)
	call(http.MethodGet, list+"?group=unknown", token, "", httpx.CodeInvalidParam, nil)

	call(http.MethodGet, list+"/bad-id", token, "", httpx.CodeInvalidParam, nil)
	call(http.MethodGet, list+"/"+draft, token, "", httpx.CodeNotFound, nil)
	call(http.MethodGet, path, setup.otherToken, "", httpx.CodeNotFound, nil)
	var exams dto.PageResult[dto.LearnerExam]
	call(http.MethodGet, list, token, "", httpx.CodeOK, &exams)
	if exams.Total != 1 || exams.Items[0].ID != id {
		t.Fatalf("unexpected exams: %+v", exams)
	}
	var active, otherExams dto.PageResult[dto.LearnerExam]
	call(http.MethodGet, list+"?group=active&pageSize=1", token, "", httpx.CodeOK, &active)
	call(http.MethodGet, list+"?group=other&pageSize=1", token, "", httpx.CodeOK, &otherExams)
	if active.Total != 1 || active.Items[0].ID != id || otherExams.Total != 0 {
		t.Fatalf("unexpected learner exam groups: active=%+v other=%+v", active, otherExams)
	}

	type examView struct {
		NextAttempt int
		Attempts    []dto.ExamAttemptSummary
		Active      *struct {
			ID                 string
			DeadlineAt         time.Time
			CurrentPaperItemID *uint64
			Items              []struct {
				ID      uint64
				Stem    string
				Options []struct {
					ID      uint64
					Content string
				}
				dto.LearnerExamAnswer
			}
		}
	}
	var detail examView
	read := func() {
		t.Helper()
		var raw json.RawMessage
		call(http.MethodGet, path, token, "", httpx.CodeOK, &raw)
		for _, private := range []string{"schemaVersion", "doc", "answerKey", "explanation", "ruleGroupId", "awardedPoints"} {
			if strings.Contains(string(raw), `"`+private+`"`) {
				t.Fatalf("learner response contains %s: %s", private, raw)
			}
		}
		detail = examView{}
		check(json.Unmarshal(raw, &detail))
	}
	read()
	if detail.NextAttempt != 1 || detail.Active != nil {
		t.Fatalf("unexpected state before start: %+v", detail)
	}
	call(http.MethodPost, path+"/start", token, `{"attemptNo":1}`, httpx.CodeOK, nil)
	read()
	first := detail.Active
	if first == nil || len(first.Items) != 1 || !first.DeadlineAt.Equal(*input.EndAt) ||
		!strings.Contains(first.Items[0].Stem, "<p>发布时题干</p>") ||
		!strings.Contains(first.Items[0].Options[0].Content, "<p>") {
		t.Fatalf("unexpected active paper: %+v", first)
	}
	item := first.Items[0]
	attempt := path + "/attempts/" + first.ID
	positionPath := attempt + "/current-question"
	position := `{"currentPaperItemId":` + strconv.FormatUint(item.ID, 10) + `}`
	if first.CurrentPaperItemID != nil {
		t.Fatalf("unexpected initial position: %v", *first.CurrentPaperItemID)
	}
	call(http.MethodPut, positionPath, "", position, httpx.CodeUnauthorized, nil)
	call(http.MethodPut, positionPath, setup.otherToken, position, httpx.CodeNotFound, nil)
	call(http.MethodPut, positionPath, setup.peerToken, position, httpx.CodeNotFound, nil)
	call(http.MethodPut, positionPath, token, `{}`, httpx.CodeInvalidParam, nil)
	call(http.MethodPut, positionPath, token, position, httpx.CodeOK, nil)
	read()
	if detail.Active == nil || detail.Active.CurrentPaperItemID == nil ||
		*detail.Active.CurrentPaperItemID != item.ID || detail.Active.Items[0].Revision != 0 {
		t.Fatalf("position did not persist independently of the answer: %+v", detail.Active)
	}
	answerPath := attempt + "/answers/" + strconv.FormatUint(item.ID, 10)
	answer := func(id uint64) string {
		return `{"revision":0,"answer":{"optionIds":[` + strconv.FormatUint(id, 10) + `]}}`
	}
	call(
		http.MethodPut,
		answerPath,
		setup.peerToken,
		answer(item.Options[0].ID),
		httpx.CodeNotFound,
		nil,
	)
	call(http.MethodPost, attempt+"/submit", setup.peerToken, "", httpx.CodeNotFound, nil)
	call(http.MethodPut, answerPath, token, `{"selected":[]}`, httpx.CodeInvalidParam, nil)
	call(http.MethodPut, answerPath, token, answer(0), httpx.CodeInvalidParam, nil)
	call(http.MethodPut, answerPath, token, `{"revision":0}`, httpx.CodeInvalidParam, nil)
	call(
		http.MethodPut,
		answerPath,
		token,
		`{"revision":0,"answer":{"unexpected":true}}`,
		httpx.CodeInvalidParam,
		nil,
	)
	call(
		http.MethodPut,
		answerPath,
		token,
		`{"revision":0,"answer":{"optionIds":[],"blanks":{}}}`,
		httpx.CodeInvalidParam,
		nil,
	)
	call(http.MethodPut, answerPath, token, answer(item.Options[0].ID), httpx.CodeOK, nil)
	call(http.MethodPut, answerPath, token, answer(item.Options[0].ID), httpx.CodeOK, nil)
	call(http.MethodPut, answerPath, token, answer(item.Options[1].ID), httpx.CodeConflict, nil)
	call(http.MethodPost, path+"/start", token, `{"attemptNo":1}`, httpx.CodeOK, nil)
	read()
	if detail.Active == nil || detail.Active.ID != first.ID ||
		detail.Active.Items[0].Revision != 1 ||
		detail.Active.Items[0].Answer == nil ||
		len(detail.Active.Items[0].Answer.OptionIDs) != 1 ||
		detail.Active.Items[0].Answer.OptionIDs[0] != item.Options[0].ID {
		t.Fatalf("saved answer was not restored: %+v", detail.Active)
	}

	call(http.MethodPost, attempt+"/submit", token, "", httpx.CodeOK, nil)
	call(http.MethodPost, attempt+"/submit", token, "", httpx.CodeOK, nil)
	call(http.MethodPut, positionPath, token, position, httpx.CodeConflict, nil)
	read()
	if detail.NextAttempt != 2 || detail.Active != nil || len(detail.Attempts) != 1 ||
		detail.Attempts[0].Score != nil || detail.Attempts[0].Passed != nil {
		t.Fatalf("result disclosed before close or unexpected next attempt: %+v", detail)
	}
	recordsPath := "/api/v1/org/exam-records"
	readRecords := func(token, query string) dto.PageResult[dto.LearnerExamRecord] {
		t.Helper()
		var result dto.PageResult[dto.LearnerExamRecord]
		call(http.MethodGet, recordsPath+query, token, "", httpx.CodeOK, &result)
		return result
	}
	call(http.MethodGet, recordsPath, "", "", httpx.CodeUnauthorized, nil)
	call(http.MethodGet, recordsPath+"?status=no", token, "", httpx.CodeInvalidParam, nil)
	pending := readRecords(token, "?status=manual")
	if pending.Total != 1 || pending.Items[0].Score != nil || pending.Items[0].Passed != nil ||
		pending.Items[0].Title != "考核" {
		t.Fatalf("unexpected unpublished record: %+v", pending)
	}
	for _, otherToken := range []string{setup.otherToken, setup.peerToken} {
		if records := readRecords(otherToken, ""); records.Total != 0 {
			t.Fatalf("other learner saw records: %+v", records)
		}
	}
	call(http.MethodPost, path+"/start", token, `{"attemptNo":2}`, httpx.CodeOK, nil)
	read()
	if detail.Active == nil || detail.Active.ID == first.ID ||
		detail.Active.Items[0].Answer != nil ||
		detail.Active.CurrentPaperItemID != nil {
		t.Fatalf("second attempt did not receive a fresh paper: %+v", detail.Active)
	}
	ongoing := readRecords(token, "?status=in_progress")
	if ongoing.Total != 1 || ongoing.Items[0].ID != detail.Active.ID ||
		ongoing.Items[0].StartedAt.IsZero() {
		t.Fatalf("unexpected ongoing record: %+v", ongoing)
	}
	const managementPath = "/api/v1/org/training/exam-records"
	readManaged := func(token, query string) dto.PageResult[dto.ManagedExamRecord] {
		t.Helper()
		var rows dto.PageResult[dto.ManagedExamRecord]
		call(http.MethodGet, managementPath+query, token, "", httpx.CodeOK, &rows)
		return rows
	}
	call(http.MethodGet, managementPath, "", "", httpx.CodeUnauthorized, nil)
	call(http.MethodGet, managementPath, setup.peerToken, "", httpx.CodeForbidden, nil)
	if got := readManaged(setup.otherToken, ""); got.Total != 0 {
		t.Fatalf("records crossed tenants: %+v", got)
	}
	for _, query := range []string{"?passed=unknown", "?status=unknown", "?from=x", "?from=2026-12-04T00:00:00Z&until=2026-12-03T00:00:00Z"} {
		call(http.MethodGet, managementPath+query, token, "", httpx.CodeInvalidParam, nil)
	}
	afterStart := first.DeadlineAt.Add(-24 * time.Hour).UTC().Format(time.RFC3339)
	beforeEnd := first.DeadlineAt.Add(24 * time.Hour).UTC().Format(time.RFC3339)
	filtered := readManaged(
		token,
		"?learner=exam-learner&title=考核&status=submitted&passed=true&from="+afterStart+"&until="+beforeEnd,
	)
	if filtered.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].ID != first.ID ||
		filtered.Items[0].Title != "考核" {
		t.Fatalf("unexpected managed record: %+v", filtered)
	}
	if got := readManaged(token, "?pageSize=1&page=1"); got.Total != 2 || len(got.Items) != 1 ||
		got.Items[0].ID != detail.Active.ID {
		t.Fatalf("unexpected first records page: %+v", got)
	}
	for _, query := range []string{"?learner=missing", "?title=missing", "?until=" + afterStart, "?from=" + beforeEnd, "?passed=false"} {
		if got := readManaged(token, query); got.Total != 0 {
			t.Fatalf("unexpected records %s: %+v", query, got)
		}
	}
	secondPositionPath := path + "/attempts/" + detail.Active.ID + "/current-question"
	call(http.MethodPut, secondPositionPath, token, position, httpx.CodeNotFound, nil)
	a, e := svc.Q.ExamAttempt, svc.Q.Exam
	closed := time.Now().Add(-time.Second)
	_, err = a.Where(a.ID.Eq(detail.Active.ID)).UpdateSimple(a.DeadlineAt.Value(closed))
	check(err)
	waiting := readRecords(token, "?pageSize=1")
	if waiting.Total != 2 || len(waiting.Items) != 1 ||
		waiting.Items[0].ID != detail.Active.ID || !waiting.Items[0].AwaitingAutoSubmit ||
		waiting.Items[0].Status != enums.ExamAttemptStatusInProgress ||
		waiting.Items[0].SubmitType != nil || waiting.Items[0].SubmittedAt != nil ||
		waiting.Items[0].PendingReview {
		t.Fatalf("expected a record awaiting automatic submission: %+v", waiting)
	}
	for _, status := range []string{"in_progress", "timeout"} {
		if filtered := readRecords(token, "?status="+status); filtered.Total != 0 {
			t.Fatalf("unsettled attempt included in %s: %+v", status, filtered)
		}
	}
	secondPosition := `{"currentPaperItemId":` + strconv.FormatUint(
		detail.Active.Items[0].ID,
		10,
	) + `}`
	call(http.MethodPut, secondPositionPath, token, secondPosition, httpx.CodeConflict, nil)
	expired, err := a.Where(a.ID.Eq(detail.Active.ID)).First()
	check(err)
	if expired.Status != enums.ExamAttemptStatusSubmitted || expired.CurrentPaperItemID != nil {
		t.Fatalf("position write did not settle the expired attempt correctly: %+v", expired)
	}
	_, err = e.Where(e.ID.Eq(id)).UpdateSimple(e.EndAt.Value(closed))
	check(err)
	check(services.ExamAttemptService.SettleExpired(t.Context(), setup.db))
	read()
	if detail.Active != nil || detail.NextAttempt != 0 || len(detail.Attempts) != 2 ||
		detail.Attempts[0].SubmitType == nil || *detail.Attempts[0].SubmitType != enums.ExamSubmitTypeTimeout ||
		detail.Attempts[0].Score == nil || *detail.Attempts[0].Score != 0 ||
		detail.Attempts[1].Score == nil || *detail.Attempts[1].Score != 2 {
		t.Fatalf("unexpected final results: %+v", detail.Attempts)
	}
	result := readRecords(token, "?keyword=考核&pageSize=1&page=2")
	if result.Total != 2 || len(result.Items) != 1 || result.Items[0].ID != first.ID ||
		result.Items[0].Score == nil ||
		*result.Items[0].Score != 2 {
		t.Fatalf("unexpected paged results: %+v", result)
	}
	automatic := readRecords(token, "?status=timeout")
	if automatic.Total != 1 || len(automatic.Items) != 1 ||
		automatic.Items[0].AwaitingAutoSubmit || automatic.Items[0].Score == nil ||
		*automatic.Items[0].Score != 0 {
		t.Fatalf("unexpected automatic submission: %+v", automatic)
	}

}
