package training

import (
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

func TestOptionalAnswerScoring(t *testing.T) {
	must := mustSucceed(t)
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(err)
	conn, err := db.DB()
	must(err)
	t.Cleanup(func() { _ = conn.Close() })
	must(db.AutoMigrate(model.Models...))
	tenant.Register(db)
	org := model.Organization{Code: "optional", Name: "测试组织"}
	must(db.Create(&org).Error)
	svc := NewScope(tenant.DB(db, tenant.WithOrganization(t.Context(), org.ID)), "author")
	learner := model.User{Username: "learner", PasswordHash: "unused"}
	must(svc.Q.User.Create(&learner))
	svc = NewScope(svc.DB, learner.ID)
	text := questioncontent.FromText
	options := []dto.Choice{{ClientID: 1, Content: text("甲")}, {ClientID: 2, Content: text("乙")}}
	blank := questioncontent.Document(
		`{"schemaVersion":2,"doc":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"blank","attrs":{"id":"a"}},{"type":"blank","attrs":{"id":"b"}}]}]}}`,
	)
	must(TrainingService.SaveQuestions(svc, []dto.Question{
		{
			Kind:         qkind.QuestionKindSingleChoice,
			Stem:         text("单选"),
			Options:      options,
			AllowShuffle: true,
		},
		{Kind: qkind.QuestionKindMultipleChoice, Stem: text("多选"), Options: options},
		{Kind: qkind.QuestionKindTrueFalse, Stem: text("判断"), Options: options},
		{
			Kind:      qkind.QuestionKindFillBlank,
			Stem:      blank,
			AnswerKey: dto.AnswerKey{Blanks: dto.BlankSettings{"a": {Answer: "甲"}}},
		},
		{
			Kind:      qkind.QuestionKindSingleChoice,
			Stem:      text("有答案"),
			Options:   options,
			AnswerKey: dto.AnswerKey{OptionIDs: []uint64{1}},
		},
		{Kind: qkind.QuestionKindEssay, Stem: text("问答")},
	}))
	bank, err := TrainingService.Questions(svc)
	must(err)
	var ids []string
	var items []dto.MaterialItem
	for _, q := range bank {
		ids = append(ids, q.ID)
		points := 5
		if q.Kind == qkind.QuestionKindTrueFalse {
			points = 2
		}
		items = append(items, dto.MaterialItem{QuestionID: q.ID, Points: points})
	}
	page := dto.PageQuery{Page: 1, PageSize: 10}
	id, err := TrainingService.SavePractice(svc,
		0,
		dto.PracticeInput{
			Title:       "练习",
			QuestionIDs: ids,
			Publish:     true,
			Audience:    dto.Audience{All: true},
		},
	)
	must(err)
	must(TrainingService.StartPractice(svc, id))
	detail, err := TrainingService.PracticeDetail(svc, id, true)
	must(err)
	for _, item := range detail.Items {
		var answer dto.Answer
		switch item.Kind {
		case qkind.QuestionKindEssay:
			answer.Text = ptr("作答")
		case qkind.QuestionKindFillBlank:
			answer.Blanks = map[string]string{"b": "任意"}
		default:
			answer.OptionIDs = []uint64{item.Options[0].ID}
		}
		must(
			TrainingService.SubmitPractice(svc,
				id,
				dto.PracticeSubmission{
					ItemID:    item.ItemID,
					Round:     1,
					AttemptNo: 1,
					Answer:    &answer,
				},
			),
		)
	}
	detail, err = TrainingService.PracticeDetail(svc, id, true)
	must(err)
	if !detail.Completed || detail.Answered != 6 || detail.Correct != 1 {
		t.Fatal("incorrect practice totals")
	}
	for _, item := range detail.Items {
		if item.First == nil || (item.First.Correct != nil) != (item.Stem.Text() == "有答案") {
			t.Fatalf("unexpected verdict for %s", item.Stem.Text())
		}
	}
	roster, err := TrainingService.PracticeRoster(svc, id, page)
	must(err)
	if len(roster.Items) != 1 || roster.Items[0].ObjectiveCount != 1 ||
		roster.Items[0].Correct != 1 {
		t.Fatalf("unexpected practice rate: %+v", roster)
	}
	must(
		TrainingService.SavePaper(
			svc,
			dto.Material{NamedItem: dto.NamedItem{Name: "混合试卷"}, Items: items},
		),
	)
	papers, err := TrainingService.Papers(svc, page, "")
	must(err)
	paper := papers.Items[0]
	fixed := dto.ExamRuleInput{
		RuleType: ptr(enums.ExamRuleTypeFixedPaper),
		Config:   dto.ExamRuleConfig{PaperID: paper.ID, PaperVersionID: paper.VersionID},
	}
	check, err := TrainingService.CheckExamRule(svc, fixed)
	must(err)
	if check.ShuffleEligible != 1 || check.UnkeyedObjectiveCount != 4 ||
		check.UnkeyedObjectivePoints != 17 {
		t.Fatalf("unexpected fixed paper preview: %+v", check)
	}
	group := dto.ExamRuleGroup{
		ID: 1, QuestionKind: qkind.QuestionKindSingleChoice, QuestionCount: 1, PointsPerQuestion: 2,
	}
	overlap := group
	overlap.ID, overlap.PointsPerQuestion = 2, 3
	check, err = TrainingService.CheckExamRule(svc, dto.ExamRuleInput{
		RuleType: ptr(enums.ExamRuleTypeRandomRules),
		Config:   dto.ExamRuleConfig{Groups: []dto.ExamRuleGroup{group, overlap}},
	})
	must(err)
	if check.ShuffleEligible != 1 || check.UnkeyedObjectiveCount != 1 ||
		check.UnkeyedObjectivePoints != 0 {
		t.Fatalf("expected one distinct unkeyed candidate without a fixed score: %+v", check)
	}

	now := time.Now()
	exam, err := TrainingService.SaveExam(svc,
		"",
		dto.ExamInput{
			Title:           "考试",
			Publish:         true,
			StartAt:         ptr(now.Add(-time.Minute)),
			EndAt:           ptr(now.Add(time.Hour)),
			DurationSeconds: ptr(1200),
			MaxAttempts:     1,
			PassScore:       ptr(10),
			Audience:        dto.ExamAudience{Audience: dto.Audience{Users: []string{svc.User}}},
			Rule:            fixed,
		},
	)
	must(err)
	svc.ExamWindow = "85f8081b-a66e-4e04-bfeb-d3bd36fdd5a8"
	must(TrainingService.StartLearnerExam(svc, exam, 1))
	view, err := TrainingService.LearnerExam(svc, exam)
	must(err)
	attempt := view.Active
	for _, item := range attempt.Items {
		var answer dto.Answer
		switch item.Kind {
		case qkind.QuestionKindEssay:
			answer.Text = ptr("人工评分")
		case qkind.QuestionKindFillBlank:
			answer.Blanks = map[string]string{"b": "作答"}
		case qkind.QuestionKindTrueFalse:
			continue
		default:
			answer.OptionIDs = []uint64{item.Options[1].ID}
		}
		_, err = TrainingService.SaveLearnerExamAnswer(svc,
			exam,
			attempt.ID,
			item.ID,
			dto.LearnerExamAnswer{Answer: &answer},
		)
		must(err)
	}
	must(TrainingService.SubmitLearnerExam(svc, exam, attempt.ID))
	review, err := TrainingService.ExamAttemptDetail(NewScope(svc.DB, "author"), exam, attempt.ID)
	must(err)
	if review.Score != nil {
		t.Fatal("answered essay must wait for manual grading")
	}
	var essayID uint64
	for _, item := range review.Items {
		if item.Content.Kind == qkind.QuestionKindEssay {
			essayID = item.ID
			if item.AwardedPoints != nil {
				t.Fatal("essay received automatic credit")
			}
			continue
		}
		want := 5
		if item.Content.Kind == qkind.QuestionKindTrueFalse || item.Content.Stem.Text() == "有答案" {
			want = 0
		}
		if item.AwardedPoints == nil || *item.AwardedPoints != want {
			t.Fatalf("wrong award for %s: %+v", item.Content.Stem.Text(), item)
		}
	}
	must(
		TrainingService.SaveExamReview(
			NewScope(svc.DB, "author"),
			exam,
			attempt.ID,
			dto.ExamReviewInput{
				Revision: review.ReviewRevision,
				Complete: true,
				Items:    []dto.ExamReviewItem{{ID: essayID, AwardedPoints: ptr(3)}},
			},
		),
	)
	final, err := TrainingService.ExamAttemptDetail(NewScope(svc.DB, "author"), exam, attempt.ID)
	must(err)
	if final.Score == nil || *final.Score != 18 {
		t.Fatalf("expected three full-credit answers and three manual points: %+v", final.Score)
	}
}
