package integration

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

func TestMixedExamReview(t *testing.T) {
	setup := newTrainingFixture(t)
	svc, exam, call := setup.svc, setup.input, setup.call
	token, peer, outsider := setup.token, setup.peerToken, setup.otherToken
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	doc := questioncontent.FromText
	essay := dto.Question{
		Kind:         qkind.QuestionKindEssay,
		Stem:         doc("请说明理由"),
		AnswerKey:    dto.AnswerKey{Reference: doc("示范")},
		GradingNotes: doc("内部给分标准"),
	}
	must(services.QuestionService.Save(svc, []dto.Question{essay, essay}))
	exam.Rule.Config.Groups = append(
		exam.Rule.Config.Groups,
		dto.ExamRuleGroup{
			ID:                2,
			QuestionKind:      qkind.QuestionKindEssay,
			QuestionCount:     2,
			PointsPerQuestion: 10,
		},
	)
	exam.Title = "混合卷"
	exam.Publish = true
	id, err := services.ExamService.Save(svc, "", exam)
	must(err)
	base := "/api/v1/org/exams/" + id
	call("POST", base+"/start", token, `{"attemptNo":1}`, httpx.CodeOK, nil)
	detail, err := services.ExamAttemptService.Detail(svc, id)
	must(err)
	active := detail.Active
	if active == nil || len(active.Items) != 3 {
		t.Fatalf("missing mixed paper: %+v", detail)
	}
	var essays []dto.LearnerExamItem
	var objective dto.LearnerExamItem
	for _, row := range active.Items {
		if row.Kind == qkind.QuestionKindEssay {
			essays = append(essays, row)
		} else {
			objective = row
		}
	}
	if len(essays) != 2 || objective.ID == 0 {
		t.Fatalf("unexpected mixed paper: %+v", active.Items)
	}
	attempt := base + "/attempts/" + active.ID
	detailPath := "/api/v1/org/training/exams/" + id + "/attempts/" + active.ID
	review := detailPath + "/review"
	ans := fmt.Sprintf("%s/answers/%d", attempt, essays[0].ID)
	call(
		"PUT",
		ans,
		token,
		`{"revision":0,"answer":{"optionIds":[1]}}`,
		httpx.CodeInvalidParam,
		nil,
	)
	answer := `{"revision":0,"answer":{"text":"甲\n乙"}}`
	call("PUT", ans, token, answer, httpx.CodeOK, nil)
	call("PUT", ans, token, answer, httpx.CodeOK, nil)
	call("PUT", ans, token, `{"revision":0,"answer":{"text":"旧版"}}`, httpx.CodeConflict, nil)
	var raw json.RawMessage
	call("GET", base, token, "", httpx.CodeOK, &raw)
	if strings.Contains(string(raw), "gradingNotes") ||
		strings.Contains(string(raw), "answerKey") ||
		!strings.Contains(string(raw), `甲\n乙`) {
		t.Fatalf("unexpected active exam fields: %s", raw)
	}
	call(
		"PUT",
		fmt.Sprintf("%s/answers/%d", attempt, essays[1].ID),
		token,
		`{"revision":0,"answer":{"text":" \ufeff \u3000"}}`,
		httpx.CodeOK,
		nil,
	)
	call(
		"PUT",
		fmt.Sprintf("%s/answers/%d", attempt, objective.ID),
		token,
		fmt.Sprintf(`{"revision":0,"answer":{"optionIds":[%d]}}`, objective.Options[0].ID),
		httpx.CodeOK,
		nil,
	)
	call("POST", attempt+"/submit", token, "", httpx.CodeOK, nil)
	call("GET", attempt+"/results", token, "", httpx.CodeNotFound, nil)
	call("PUT", review, "", `{"revision":0}`, httpx.CodeUnauthorized, nil)
	call("PUT", review, peer, `{"revision":0}`, httpx.CodeForbidden, nil)
	call("PUT", review, outsider, `{"revision":0}`, httpx.CodeNotFound, nil)
	var records dto.PageResult[dto.ManagedExamRecord]
	call(
		"GET",
		"/api/v1/org/training/exam-records?pendingReview=true",
		token,
		"",
		httpx.CodeOK,
		&records,
	)
	if records.Total != 1 || !records.Items[0].PendingReview || records.Items[0].Passed != nil ||
		records.Items[0].Score != nil {
		t.Fatalf("pending state: %+v", records)
	}
	score := func(revision, points int, complete bool, itemID uint64) string {
		return fmt.Sprintf(
			`{"revision":%d,"complete":%t,"items":[{"id":%d,"awardedPoints":%d,"reviewComment":"已说明核心理由"}]}`,
			revision,
			complete,
			itemID,
			points,
		)
	}
	// 应考身份不影响管理端查看答卷和阅卷，学员端仍按原规则公布成绩。
	call("GET", detailPath, token, "", httpx.CodeOK, nil)
	call(
		"PUT",
		review,
		setup.graderToken,
		score(0, 5, false, essays[1].ID),
		httpx.CodeInvalidParam,
		nil,
	)
	call(
		"PUT",
		review,
		setup.graderToken,
		score(0, 1, false, objective.ID),
		httpx.CodeInvalidParam,
		nil,
	)
	call(
		"PUT",
		review,
		setup.graderToken,
		score(0, 11, false, essays[0].ID),
		httpx.CodeInvalidParam,
		nil,
	)
	call(
		"PUT",
		review,
		setup.graderToken,
		`{"revision":0,"complete":true}`,
		httpx.CodeInvalidParam,
		nil,
	)
	call("PUT", review, token, score(0, 0, false, essays[0].ID), httpx.CodeOK, nil)
	call("PUT", review, setup.graderToken, score(0, 6, true, essays[0].ID), httpx.CodeConflict, nil)
	saved, err := services.ExamService.AttemptDetail(setup.grader, id, active.ID)
	must(err)
	if !saved.PendingReview || saved.ReviewRevision != 1 || saved.Score != nil {
		t.Fatalf("unexpected draft review: %+v", saved)
	}
	for _, row := range saved.Items {
		if row.Content.Kind == qkind.QuestionKindEssay &&
			(row.AwardedPoints == nil || *row.AwardedPoints != 0 || row.Content.GradingNotes.Text() != "内部给分标准") {
			t.Fatalf("draft item: %+v", row)
		}
	}
	call("PUT", review, setup.graderToken, score(1, 6, true, essays[0].ID), httpx.CodeOK, nil)
	call("PUT", review, setup.graderToken, score(2, 9, true, essays[0].ID), httpx.CodeConflict, nil)
	detail, err = services.ExamAttemptService.Detail(svc, id)
	must(err)
	if detail.Attempts[0].Score != nil || detail.Attempts[0].PendingReview {
		t.Fatalf("score released too soon: %+v", detail.Attempts[0])
	}
	call("GET", attempt+"/results", token, "", httpx.CodeNotFound, nil)
	// Time out a new attempt with an essay answer. The first completed attempt must
	// remain visible independently of the second attempt's grading progress.
	call("POST", base+"/start", token, `{"attemptNo":2}`, httpx.CodeOK, nil)
	second, err := services.ExamAttemptService.Detail(svc, id)
	must(err)
	var secondEssayID uint64
	for _, row := range second.Active.Items {
		if row.Kind == qkind.QuestionKindEssay {
			secondEssayID = row.ID
			call(
				"PUT",
				fmt.Sprintf("%s/attempts/%s/answers/%d", base, second.Active.ID, row.ID),
				token,
				answer,
				httpx.CodeOK,
				nil,
			)
			break
		}
	}
	a, e := svc.Q.ExamAttempt, svc.Q.Exam
	closed := time.Now().Add(-time.Second)
	_, err = a.Where(a.ID.Eq(second.Active.ID)).UpdateSimple(a.DeadlineAt.Value(closed))
	must(err)
	_, err = e.Where(e.ID.Eq(id)).UpdateSimple(e.EndAt.Value(closed))
	must(err)
	detail, err = services.ExamAttemptService.Detail(svc, id)
	must(err)
	if len(detail.Attempts) != 2 || !detail.Attempts[0].PendingReview ||
		detail.Attempts[0].Score != nil ||
		*detail.Attempts[0].SubmitType != enums.ExamSubmitTypeTimeout ||
		detail.Attempts[1].Score == nil ||
		*detail.Attempts[1].Score != 8 ||
		detail.Attempts[1].Passed == nil ||
		!*detail.Attempts[1].Passed {
		t.Fatalf("mixed results: %+v", detail.Attempts)
	}
	call(
		"GET",
		base+"/attempts/"+second.Active.ID+"/blank-results",
		token,
		"",
		httpx.CodeNotFound,
		nil,
	)
	call("GET", base+"/attempts/"+second.Active.ID+"/results", token, "", httpx.CodeNotFound, nil)
	call("GET", attempt+"/results", peer, "", httpx.CodeNotFound, nil)
	call("GET", attempt+"/results", token, "", httpx.CodeOK, &raw)
	var feedback struct {
		Essays []struct {
			AwardedPoints int
			ReviewComment string
			Answer        *dto.Answer
		}
	}
	must(json.Unmarshal(raw, &feedback))
	results := feedback.Essays
	if len(results) != 2 || results[0].AwardedPoints != 6 ||
		results[0].ReviewComment != "已说明核心理由" ||
		results[0].Answer.TextValue() != "甲\n乙" ||
		results[1].AwardedPoints != 0 ||
		strings.Contains(string(raw), "gradingNotes") {
		t.Fatalf("unexpected learner feedback: %s", raw)
	}

	// Grant the peer results access first, then grading access, exercising the two
	// permissions separately with an existing login session.
	reviewer, err := svc.Q.User.Where(svc.Q.User.Username.Eq("exam-peer")).First()
	must(err)
	role := model.Role{Name: "阅卷组", RoleType: enums.RoleTypeCustom}
	must(svc.Q.Role.Create(&role))
	must(svc.Q.UserRole.Create(&model.UserRole{UserID: reviewer.ID, RoleID: role.ID}))
	grant := func(code string) {
		perm := model.Permission{Code: code, Name: code, Module: "exam"}
		must(svc.Q.Permission.Create(&perm))
		must(
			svc.Q.RolePermission.Create(
				&model.RolePermission{RoleID: role.ID, PermissionID: perm.ID},
			),
		)
	}
	grant("exam:results")
	secondDetailPath := "/api/v1/org/training/exams/" + id + "/attempts/" + second.Active.ID
	finalScore := score(0, 0, true, secondEssayID)
	call("GET", secondDetailPath, peer, "", httpx.CodeOK, nil)
	call("PUT", secondDetailPath+"/review", peer, finalScore, httpx.CodeForbidden, nil)
	grant("exam:grade")
	call("PUT", secondDetailPath+"/review", peer, finalScore, httpx.CodeOK, nil)
	attemptDetail, err := services.ExamService.AttemptDetail(svc, id, second.Active.ID)
	must(err)
	if attemptDetail.ReviewedBy == nil || *attemptDetail.ReviewedBy != reviewer.ID ||
		attemptDetail.ReviewedAt == nil ||
		attemptDetail.PendingReview ||
		attemptDetail.Score == nil ||
		*attemptDetail.Score != 0 ||
		attemptDetail.Passed == nil ||
		*attemptDetail.Passed {
		t.Fatalf("unexpected final zero: %+v", attemptDetail.ExamAttemptSummary)
	}
	call("GET", base+"/attempts/"+second.Active.ID+"/results", token, "", httpx.CodeOK, nil)

}
