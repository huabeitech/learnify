package training

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

func mustSucceed(t *testing.T) func(error) {
	return func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestFillBlankLifecycle(t *testing.T) {
	must := mustSucceed(t)
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(err)
	conn, err := db.DB()
	must(err)
	t.Cleanup(func() { _ = conn.Close() })
	must(db.AutoMigrate(model.Models...))
	tenant.Register(db)
	org := model.Organization{Code: "blank", Name: "填空验收"}
	must(db.Create(&org).Error)
	svc := NewScope(tenant.DB(db, tenant.WithOrganization(t.Context(), org.ID)), "author")
	learner := model.User{Username: "learner", PasswordHash: "unused"}
	must(svc.Q.User.Create(&learner))
	svc = NewScope(svc.DB, learner.ID)
	question := dto.Question{
		Kind: qkind.QuestionKindFillBlank, Explanation: questioncontent.FromText("解析"),
		Stem: questioncontent.Document(
			`{"schemaVersion":2,"doc":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"blank","attrs":{"id":"area","widthCh":12}},{"type":"blank","attrs":{"id":"perimeter"}}]}]}}`,
		),
		AnswerKey: dto.AnswerKey{Blanks: dto.BlankSettings{
			"area":      {Answer: " 24 ", Alternatives: []string{"二十四", " 二十四 ", "24", ""}},
			"perimeter": {Answer: "20"},
		}},
	}
	must(TrainingService.SaveQuestions(svc, []dto.Question{question}))
	bank, err := TrainingService.Questions(svc)
	must(err)
	q := bank[0]
	if !slices.Equal(q.BlankIDs, []string{"area", "perimeter"}) ||
		q.AnswerKey.Blanks["area"].Answer != "24" ||
		!slices.Equal(q.AnswerKey.Blanks["area"].Alternatives, []string{"二十四"}) {
		t.Fatalf("unexpected saved question: %+v", q)
	}
	for _, change := range []func(*dto.Question){
		func(q *dto.Question) { q.Stem = questioncontent.FromText("____") },
		func(q *dto.Question) {
			q.Stem = questioncontent.Document(strings.Replace(string(q.Stem), "perimeter", "area", 1))
		},
		func(q *dto.Question) { q.AnswerKey.Blanks = dto.BlankSettings{"unknown": {Answer: "24"}} },
		func(q *dto.Question) { q.Kind = qkind.QuestionKindTrueFalse },
		func(q *dto.Question) { q.Explanation = q.Stem },
	} {
		invalid := q
		change(&invalid)
		if err := TrainingService.SaveQuestions(svc, []dto.Question{invalid}); err == nil {
			t.Fatal("accepted malformed fill-in question")
		}
	}
	inputs := map[string]string{"area": " 二十四 ", "perimeter": "20"}
	for _, wrong := range []map[string]string{{"area": "24"}, {"area": "20", "perimeter": "24"}, {"area": "24.0", "perimeter": "20"}} {
		if blankAnswersCorrect(q.AnswerKey.Blanks, wrong) {
			t.Fatal("incorrect or partial answer received credit")
		}
	}
	t.Run("practice", func(t *testing.T) {
		must := mustSucceed(t)
		id, err := TrainingService.SavePractice(svc,
			0,
			dto.PracticeInput{
				Title:       "练习",
				QuestionIDs: []string{q.ID},
				Audience:    dto.Audience{All: true},
				Publish:     true,
			},
		)
		must(err)
		must(TrainingService.StartPractice(svc, id))
		detail, err := TrainingService.PracticeDetail(svc, id, true)
		must(err)
		item := detail.Items[0]
		if len(item.AnswerKey.Blanks) != 0 || len(item.BlankIDs) != 2 {
			t.Fatal("incorrect unsolved question projection")
		}
		attempt := dto.PracticeSubmission{
			Round:     1,
			ItemID:    item.ItemID,
			AttemptNo: 1,
			Answer:    &dto.Answer{Blanks: map[string]string{"area": "24"}},
		}
		must(TrainingService.SubmitPractice(svc, id, attempt))
		must(TrainingService.SubmitPractice(svc, id, attempt))
		detail, err = TrainingService.PracticeDetail(svc, id, true)
		must(err)
		if *detail.Items[0].First.Correct || len(detail.Items[0].AnswerKey.Blanks) != 2 ||
			detail.Items[0].Latest.Answer.Blanks["area"] != "24" {
			t.Fatal("incorrect partial result")
		}
		attempt.AttemptNo++
		attempt.Answer.Blanks = inputs
		must(TrainingService.SubmitPractice(svc, id, attempt))
		detail, err = TrainingService.PracticeDetail(svc, id, true)
		must(err)
		if !*detail.Items[0].Latest.Correct ||
			!maps.Equal(inputs, detail.Items[0].Latest.Answer.Blanks) {
			t.Fatal("alternative not accepted or raw text lost")
		}
	})
	t.Run("exam snapshot and revision", func(t *testing.T) {
		must := mustSucceed(t)
		now := time.Now()
		id, err := TrainingService.SaveExam(svc,
			"",
			dto.ExamInput{
				Title:           "填空考试",
				Publish:         true,
				StartAt:         ptr(now.Add(-time.Minute)),
				EndAt:           ptr(now.Add(time.Hour)),
				DurationSeconds: ptr(1200),
				MaxAttempts:     2,
				PassScore:       ptr(1),
				Audience: dto.ExamAudience{
					Audience: dto.Audience{Users: []string{svc.User}},
				},
				Rule: dto.ExamRuleInput{
					RuleType: ptr(enums.ExamRuleTypeRandomRules),
					Config: dto.ExamRuleConfig{
						Groups: []dto.ExamRuleGroup{
							{
								ID:                1,
								QuestionKind:      qkind.QuestionKindFillBlank,
								QuestionCount:     1,
								PointsPerQuestion: 5,
							},
						},
					},
				},
			},
		)
		must(err)
		q.AnswerKey.Blanks["area"] = dto.BlankSetting{Answer: "新答案"}
		must(TrainingService.SaveQuestions(svc, []dto.Question{q}))
		svc.ExamWindow = "85f8081b-a66e-4e04-bfeb-d3bd36fdd5a8"
		must(TrainingService.StartLearnerExam(svc, id, 1))
		detail, err := TrainingService.LearnerExam(svc, id)
		must(err)
		paper := detail.Active
		item := paper.Items[0]
		raw, err := json.Marshal(item)
		must(err)
		if strings.Contains(string(raw), "二十四") || strings.Contains(string(raw), "answerKey") {
			t.Fatal("key disclosed during exam")
		}
		if _, err := TrainingService.LearnerBlankResults(svc, id, paper.ID); err == nil {
			t.Fatal("premature results access")
		}
		save := func(revision int, blanks map[string]string) (*dto.LearnerExamAnswer, error) {
			return TrainingService.SaveLearnerExamAnswer(svc,
				id,
				paper.ID,
				item.ID,
				dto.LearnerExamAnswer{Revision: revision, Answer: &dto.Answer{Blanks: blanks}},
			)
		}
		if _, err := save(0, map[string]string{"unknown": "x"}); err == nil {
			t.Fatal("accepted unknown blank")
		}
		partial := map[string]string{"area": " 二十四 "}
		_, err = save(0, partial)
		must(err)
		retried, err := save(0, partial)
		must(err)
		if retried.Revision != 1 {
			t.Fatal("retry changed revision")
		}
		if _, err := save(0, inputs); err == nil {
			t.Fatal("accepted stale revision")
		}
		detail, err = TrainingService.LearnerExam(svc, id)
		must(err)
		if !maps.Equal(detail.Active.Items[0].Answer.Blanks, partial) {
			t.Fatal("partial response not restored")
		}
		_, err = save(1, map[string]string{})
		must(err)
		cleared, err := TrainingService.LearnerExam(svc, id)
		must(err)
		if cleared.Active.Items[0].Answer != nil {
			t.Fatal("cleared answer was not restored as unanswered")
		}
		_, err = save(2, inputs)
		must(err)
		must(TrainingService.SubmitLearnerExam(svc, id, paper.ID))
		review, err := TrainingService.ExamAttemptDetail(NewScope(svc.DB, "author"), id, paper.ID)
		must(err)
		if *review.Score != 5 || !maps.Equal(review.Items[0].Answer.Blanks, inputs) {
			t.Fatal("grading did not use the frozen key")
		}

		must(TrainingService.StartLearnerExam(svc, id, 2))
		detail, err = TrainingService.LearnerExam(svc, id)
		must(err)
		second := detail.Active
		_, err = TrainingService.SaveLearnerExamAnswer(svc,
			id,
			second.ID,
			second.Items[0].ID,
			dto.LearnerExamAnswer{Answer: &dto.Answer{Blanks: partial}},
		)
		must(err)
		attempts := svc.Q.ExamAttempt
		_, err = attempts.Where(attempts.ID.Eq(second.ID)).
			UpdateSimple(attempts.DeadlineAt.Value(time.Now().Add(-time.Second)))
		must(err)
		detail, err = TrainingService.LearnerExam(svc, id)
		must(err)
		if detail.Active != nil {
			t.Fatal("expired paper still open")
		}
		expired, err := TrainingService.ExamAttemptDetail(NewScope(svc.DB, "author"), id, second.ID)
		must(err)
		if *expired.Score != 0 || *expired.SubmitType != enums.ExamSubmitTypeTimeout {
			t.Fatal("partial answer on timeout received credit")
		}
		e := svc.Q.Exam
		_, err = e.Where(e.ID.Eq(id)).UpdateSimple(e.EndAt.Value(time.Now().Add(-time.Second)))
		must(err)
		results, err := TrainingService.LearnerBlankResults(svc, id, paper.ID)
		must(err)
		if len(results) != 1 || results[0].AnswerKey.Blanks["area"].Answer != "24" {
			t.Fatal("incorrect released key")
		}
		if _, err := TrainingService.LearnerBlankResults(NewScope(svc.DB, "another-user"), id, paper.ID); err == nil {
			t.Fatal("another user could read results")
		}
	})
}
