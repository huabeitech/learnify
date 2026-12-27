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

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services"
	"learnify/server/internal/services/training"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

func TestPracticeLearnerAPI(t *testing.T) {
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
	tenant.Register(db)
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
	config.SetCurrent(&config.Config{Auth: config.AuthConfig{SessionTTLHours: 1}})

	ctx := context.Background()
	const username, password = "study-learner", "password123"
	org, err := services.OrganizationService.Create(
		ctx,
		"study",
		"练习测试",
		dto.CreateUserRequest{Username: username, Password: password},
	)
	check(err)
	login, err := services.UserService.Login(ctx, username, password, dto.RequestMeta{})
	check(err)

	svc := training.NewScope(tenant.DB(db, tenant.WithOrganization(ctx, org.ID)), login.User.ID)
	correct := true
	check(training.TrainingService.SaveQuestions(svc, []dto.Question{{
		Kind: qkind.QuestionKindSingleChoice, Stem: questioncontent.FromText("测试题干"), Explanation: questioncontent.FromText("测试解析"),
		AnswerKey: dto.AnswerKey{
			OptionIDs: []uint64{1},
		}, Options: []dto.Choice{{Content: questioncontent.FromText("甲"), ClientID: 1}, {Content: questioncontent.FromText("乙")}},
	}}))
	questions, err := training.TrainingService.Questions(svc)
	check(err)
	input := dto.PracticeInput{
		Title: "测试练习", QuestionIDs: []string{questions[0].ID},
		Audience: dto.Audience{All: true}, Publish: true,
	}
	disabled, err := training.TrainingService.SavePractice(svc, 0, input)
	check(err)
	input.AllowStudy = &correct
	enabled, err := training.TrainingService.SavePractice(svc, 0, input)
	check(err)

	router := NewRouter()
	t.Run("个人复习", func(t *testing.T) {
		call := func(method, path, payload string, auth bool, code int) string {
			t.Helper()
			req := httptest.NewRequest(
				method,
				"/api/v1/org/practice-reviews"+path,
				strings.NewReader(payload),
			)
			req.Header.Set("Content-Type", "application/json")
			if auth {
				req.Header.Set("Authorization", "Bearer "+login.AccessToken)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var body struct {
				Code int
				Data json.RawMessage
			}
			if json.Unmarshal(rec.Body.Bytes(), &body) != nil || body.Code != code ||
				rec.Code != httpx.HTTPStatus(code) {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
			}
			return string(body.Data)
		}
		call("GET", "", "", false, httpx.CodeUnauthorized)
		call("GET", "?collection=bad", "", true, httpx.CodeInvalidParam)
		call("GET", "/9999", "", true, httpx.CodeNotFound)
		call("POST", "/answers", "{}", true, httpx.CodeInvalidParam)
		study, err := training.TrainingService.StudyPractice(svc, enabled)
		check(err)
		item := "/" + strconv.FormatUint(study.Items[0].ItemID, 10)
		call("PUT", item+"/favorite", "", true, httpx.CodeOK)
		for _, path := range []string{"?collection=favorites", item} {
			data := call("GET", path, "", true, httpx.CodeOK)
			if !strings.Contains(data, "测试题干") || strings.Contains(data, "测试解析") ||
				strings.Contains(data, "answerKey") {
				t.Fatal(data)
			}
		}
		call("PUT", item+"/unfavorite", "", true, httpx.CodeOK)
	})
	for _, test := range []struct {
		name          string
		id            uint64
		authenticated bool
		code          int
	}{
		{"未登录", enabled, false, httpx.CodeUnauthorized},
		{"练习不存在", enabled + 1, true, httpx.CodeNotFound},
		{"背题已关闭", disabled, true, httpx.CodeForbidden},
		{"背题已开放", enabled, true, httpx.CodeOK},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := "/api/v1/org/practices/" + strconv.FormatUint(test.id, 10) + "/study"
			req := httptest.NewRequest(http.MethodGet, path, nil)
			if test.authenticated {
				req.Header.Set("Authorization", "Bearer "+login.AccessToken)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var body struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Data    struct {
					Started bool
					Items   []struct{ Stem, Explanation string }
				}
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil ||
				rec.Code != httpx.HTTPStatus(
					test.code,
				) || body.Code != test.code || body.Message == "" {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
			}
			if test.code == httpx.CodeOK {
				if rec.Header().Get("Cache-Control") != "no-store" || body.Data.Started ||
					len(
						body.Data.Items,
					) != 1 || !strings.Contains(body.Data.Items[0].Explanation, "<p>测试解析</p>") || !strings.Contains(body.Data.Items[0].Stem, "<p>测试题干</p>") || strings.Contains(rec.Body.String(), "schemaVersion") {
					t.Fatalf("unexpected study response: %s", rec.Body)
				}
			}
		})
	}
	t.Run("practice records belong to the learner", func(t *testing.T) {
		path := "/api/v1/org/practice-records"
		get := func(query string, authenticated bool, code int) dto.PageResult[dto.PracticeRecord] {
			t.Helper()
			req := httptest.NewRequest(http.MethodGet, path+query, nil)
			if authenticated {
				req.Header.Set("Authorization", "Bearer "+login.AccessToken)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var body struct {
				Code int                                `json:"code"`
				Data dto.PageResult[dto.PracticeRecord] `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil ||
				rec.Code != httpx.HTTPStatus(code) || body.Code != code {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
			}
			return body.Data
		}
		get("", false, httpx.CodeUnauthorized)
		get("?status=unknown", true, httpx.CodeInvalidParam)
		other := model.User{Username: "another-learner", PasswordHash: "unused"}
		check(svc.Q.User.Create(&other))
		check(training.TrainingService.StartPractice(training.NewScope(svc.DB, other.ID), disabled))
		if result := get("", true, httpx.CodeOK); result.Total != 0 || result.Items == nil {
			t.Fatalf("unstarted practice appeared: %+v", result)
		}
		check(training.TrainingService.StartPractice(svc, enabled))
		detail, err := training.TrainingService.PracticeDetail(svc, enabled, true)
		check(err)
		check(training.TrainingService.SubmitPractice(svc, enabled, dto.PracticeSubmission{
			Round: 1, ItemID: detail.Items[0].ItemID, AttemptNo: 1,
			Answer: &dto.Answer{OptionIDs: []uint64{questions[0].Options[0].ID}},
		}))
		p := svc.Q.Practice
		_, err = p.Where(p.ID.Eq(enabled)).
			UpdateSimple(p.DeadlineAt.Value(time.Now().Add(-time.Minute)))
		check(err)
		result := get("?status=completed&keyword=测试&pageSize=1", true, httpx.CodeOK)
		if result.Total != 1 || len(result.Items) != 1 {
			t.Fatalf("expected one completed record: %+v", result)
		}
		record := result.Items[0]
		if record.ID != enabled || record.Round != 1 || !record.Completed || !record.Expired ||
			record.CanAnswer || record.LastAnsweredAt == nil || record.Answered != 1 ||
			record.Count != 1 || record.Graded != 1 || record.Correct != 1 {
			t.Fatalf("unexpected completed record: %+v", record)
		}
		for _, query := range []string{"?status=stopped", "?status=active", "?keyword=%25"} {
			if result := get(query, true, httpx.CodeOK); result.Total != 0 {
				t.Fatalf("%s returned unexpected records: %+v", query, result)
			}
		}
		if result := get("?page=2&pageSize=1", true, httpx.CodeOK); result.Total != 1 ||
			len(result.Items) != 0 {
			t.Fatalf("unexpected result for an out-of-range page: %+v", result)
		}
		check(training.TrainingService.StartPractice(svc, disabled))
		result = get("?status=active", true, httpx.CodeOK)
		if result.Total != 1 || len(result.Items) != 1 || result.Items[0].ID != disabled ||
			result.Items[0].LastAnsweredAt != nil || !result.Items[0].CanAnswer {
			t.Fatalf("expected an active record with no answers: %+v", result)
		}
		// Losing the invitation makes a started record read-only without removing it.
		audience := svc.Q.PracticeAudience
		_, err = audience.Where(audience.PracticeID.Eq(disabled)).Delete()
		check(err)
		result = get("?status=stopped", true, httpx.CodeOK)
		if result.Total != 1 || len(result.Items) != 1 || result.Items[0].ID != disabled ||
			result.Items[0].Expired || result.Items[0].CanAnswer || result.Items[0].Answered != 0 {
			t.Fatalf("expected an unfinished record with no invitation: %+v", result)
		}
		check(training.TrainingService.InvitePractice(svc, disabled, dto.Audience{All: true}))
	})

	t.Run("restart and removed history route", func(t *testing.T) {
		check(training.TrainingService.StartPractice(svc, disabled))
		path := "/api/v1/org/practices/" + strconv.FormatUint(disabled, 10) + "/rounds"
		for _, test := range []struct {
			method, suffix, payload string
			authenticated           bool
			code                    int
		}{
			{http.MethodPost, "", `{"round":1}`, false, httpx.CodeUnauthorized},
			{http.MethodGet, "/0", "", true, httpx.CodeNotFound},
			{http.MethodGet, "/1", "", true, httpx.CodeNotFound},
			{http.MethodPost, "", `{"round":1}`, true, httpx.CodeOK},
			{http.MethodGet, "/1", "", true, httpx.CodeNotFound},
		} {
			req := httptest.NewRequest(
				test.method,
				path+test.suffix,
				strings.NewReader(test.payload),
			)
			req.Header.Set("Content-Type", "application/json")
			if test.authenticated {
				req.Header.Set("Authorization", "Bearer "+login.AccessToken)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var body struct {
				Code int `json:"code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil ||
				rec.Code != httpx.HTTPStatus(test.code) || body.Code != test.code {
				t.Fatalf("%s %s returned HTTP %d: %s", test.method, test.suffix, rec.Code, rec.Body)
			}
		}

		req := httptest.NewRequest(http.MethodGet, strings.TrimSuffix(path, "/rounds"), nil)
		req.Header.Set("Authorization", "Bearer "+login.AccessToken)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var detail struct {
			Data map[string]json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil ||
			rec.Code != http.StatusOK || string(detail.Data["round"]) != "2" || detail.Data["previousRounds"] != nil {
			t.Fatalf("unexpected practice detail: HTTP %d: %s", rec.Code, rec.Body)
		}
	})

}
