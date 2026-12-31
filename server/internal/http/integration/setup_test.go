package integration

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
	serverhttp "learnify/server/internal/http"
	"learnify/server/internal/http/internal/testutil"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"

	"gorm.io/gorm"
)

type trainingFixture struct {
	db                                        *gorm.DB
	svc                                       *services.Scope
	input                                     dto.ExamInput
	token, peerToken, otherToken, graderToken string
	grader                                    *services.Scope
	call                                      func(method, path, token, body string, code int, data any)
}

func newTrainingFixture(t *testing.T) trainingFixture {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db := testutil.NewDB(t)
	check(db.Create(&model.AIModelRate{Model: "*", InputRate: 100, OutputRate: 100}).Error)
	tenant.Register(db)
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
	grader := model.User{Username: new("exam-grader"), PasswordHash: owner.PasswordHash}
	check(u.Create(&grader))
	role, err := svc.Q.Role.Where(svc.Q.Role.RoleType.Eq("org_admin")).First()
	check(err)
	check(svc.Q.UserRole.Create(&model.UserRole{UserID: grader.ID, RoleID: role.ID}))
	graded, err := services.AuthService.Login(
		ctx,
		grader.UsernameText(),
		password,
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	check(err)
	peer := model.User{Username: new("exam-peer"), PasswordHash: owner.PasswordHash}
	check(u.Create(&peer))
	peerLogin, err := services.AuthService.Login(
		ctx,
		peer.UsernameText(),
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
	router := serverhttp.NewRouter()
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

	return trainingFixture{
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

func (f trainingFixture) courseDraft(t *testing.T, title string) dto.SavedCourseDraft {
	t.Helper()
	draft, err := services.CourseService.SaveDraft(f.svc, 0, dto.CourseDraftInput{
		Title: title, Summary: "课程摘要",
		Lessons: []dto.CourseLessonInput{
			{Kind: enums.LessonKindText, Title: "第一章", Content: "内容"},
		},
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return draft
}
