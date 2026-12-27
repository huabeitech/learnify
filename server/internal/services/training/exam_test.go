package training

import (
	"context"
	"encoding/json"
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

func TestExamPublishFreezesSourcesAndDeduplicatesAudience(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(err)
	connection, err := db.DB()
	must(err)
	t.Cleanup(func() { _ = connection.Close() })
	must(db.AutoMigrate(model.Models...))
	tenant.Register(db)

	organization := model.Organization{Code: "exam", Name: "考试测试"}
	must(db.Create(&organization).Error)
	ctx := tenant.WithOrganization(context.Background(), organization.ID)
	s := NewScope(tenant.DB(db, ctx), "")
	parent := model.Department{Name: "研发中心"}
	must(s.Q.Department.Create(&parent))
	child := model.Department{Name: "信息安全部", ParentID: parent.ID}
	must(s.Q.Department.Create(&child))
	user := model.User{Username: "exam-user", PasswordHash: "unused", DepartmentID: &child.ID}
	must(s.Q.User.Create(&user))
	s = NewScope(s.DB, user.ID)
	direct := dto.ExamAudience{Audience: dto.Audience{Users: []string{user.ID, user.ID},
		Departments: []uint64{parent.ID}}, IncludeDescendants: true}
	count, err := TrainingService.ExamAudienceCount(s, direct)
	must(err)
	if count != 1 {
		t.Fatalf("deduplicated audience: got %d", count)
	}

	question := dto.Question{
		Kind:        qkind.QuestionKindSingleChoice,
		Stem:        questioncontent.FromText("原题"),
		Explanation: questioncontent.FromText("原解析"),
		AnswerKey: dto.AnswerKey{
			OptionIDs: []uint64{1},
		},
		Options: []dto.Choice{
			{Content: questioncontent.FromText("甲"), ClientID: 1},
			{Content: questioncontent.FromText("乙")},
		},
	}
	must(TrainingService.SaveQuestions(s, []dto.Question{question}))
	items, err := TrainingService.Questions(s)
	must(err)
	group := dto.ExamRuleGroup{
		ID:                1,
		QuestionKind:      question.Kind,
		QuestionCount:     1,
		PointsPerQuestion: 2,
	}
	overlap := group
	overlap.ID = 2
	random := dto.ExamRuleInput{RuleType: ptr(enums.ExamRuleTypeRandomRules),
		Config: dto.ExamRuleConfig{Groups: []dto.ExamRuleGroup{group, overlap}}}
	check, err := TrainingService.CheckExamRule(s, random)
	must(err)
	if check.Matched != 1 || check.QuestionCount != 2 || check.Groups[0].Candidates != 1 ||
		check.Groups[1].Candidates != 1 {
		t.Fatalf("unexpected overlap check: %+v", check)
	}

	start := time.Now().Add(time.Hour)
	input := dto.ExamInput{Title: "安全考试", StartAt: &start, EndAt: ptr(start.Add(time.Hour)),
		DurationSeconds: ptr(
			1800,
		), MaxAttempts: 1, PassScore: ptr(1), Audience: direct, Rule: random}
	id, err := TrainingService.SaveExam(s, "", input)
	must(err)
	draft, err := TrainingService.Exam(s, id)
	must(err)
	input.UpdatedAt = &draft.UpdatedAt
	input.Publish = true
	if _, err := TrainingService.SaveExam(s, id, input); err == nil {
		t.Fatal("published an impossible rule")
	}
	stillDraft, err := TrainingService.Exam(s, id)
	must(err)
	if stillDraft.Phase != dto.ExamDraft || len(stillDraft.Rule.Config.Groups) != 2 {
		t.Fatalf("failed publication changed draft: %+v", stillDraft)
	}
	if n, err := s.Q.ExamParticipant.Count(); err != nil || n != 0 {
		t.Fatalf("failed publication created participants: %d %v", n, err)
	}

	must(TrainingService.SavePaper(s, dto.Material{NamedItem: dto.NamedItem{Name: "来源试卷"},
		Items: []dto.MaterialItem{{QuestionID: items[0].ID, Points: 3}}}))
	papers, err := TrainingService.Papers(s, dto.PageQuery{Page: 1, PageSize: 10}, "")
	must(err)
	paper := papers.Items[0]
	input.Rule = dto.ExamRuleInput{RuleType: ptr(enums.ExamRuleTypeFixedPaper),
		Config: dto.ExamRuleConfig{PaperID: paper.ID, PaperVersionID: paper.VersionID}}
	_, err = TrainingService.SaveExam(s, id, input)
	must(err)
	published, err := TrainingService.Exam(s, id)
	must(err)
	if published.Phase != dto.ExamScheduled || published.Counts == nil ||
		published.Counts.Participants != 1 ||
		published.Rule.Config.PaperTitle != paper.Name ||
		*published.TotalScore != 3 {
		t.Fatalf("unexpected published exam: %+v", published)
	}
	participants, err := s.Q.ExamParticipant.Find()
	must(err)
	var matches []dto.ExamAudienceMatch
	must(json.Unmarshal([]byte(participants[0].MatchedAudiences), &matches))
	if len(participants) != 1 || len(matches) != 2 || matches[0].AudienceID == 0 ||
		matches[1].AudienceID == 0 {
		t.Fatalf("unexpected frozen matches: %+v", matches)
	}

	q := s.Q.Question
	_, err = q.Where(q.ID.Eq(items[0].ID)).
		UpdateSimple(q.Stem.Value(string(questioncontent.FromText("修改后的题"))))
	must(err)
	frozen, err := s.Q.ExamSourceQuestion.First()
	must(err)
	var content dto.ExamQuestionContent
	must(json.Unmarshal([]byte(frozen.QuestionContent), &content))
	if content.Stem.Text() != "原题" || len(content.AnswerKey.OptionIDs) != 1 ||
		frozen.PaperItemID == nil ||
		*frozen.PaperItemPoints != 3 {
		t.Fatalf("unexpected frozen question: %+v", frozen)
	}
	list, err := TrainingService.Exams(s,
		dto.PageQuery{Page: 1, PageSize: 10},
		"安全",
		dto.ExamScheduled,
		ptr(true),
		false,
	)
	must(err)
	if list.Total != 1 || list.Items[0].ID != id {
		t.Fatalf("unexpected filtered list: %+v", list)
	}
	roster, err := TrainingService.ExamRoster(s,
		id,
		dto.PageQuery{Page: 1, PageSize: 10},
		user.Username,
		"not_started",
	)
	must(err)
	if roster.Total != 1 || roster.Items[0].UserID != user.ID {
		t.Fatalf("unexpected roster: %+v", roster)
	}
	must(TrainingService.SetExamEnabled(s, id, false))
	stopped, err := TrainingService.Exam(s, id)
	must(err)
	if stopped.Enabled {
		t.Fatal("exam remained enabled")
	}
	page := dto.PageQuery{Page: 1, PageSize: 10}
	learnerList, err := TrainingService.LearnerExams(s, page)
	must(err)
	if learnerList.Total != 0 {
		t.Fatalf("disabled exam appeared in learner list: %+v", learnerList)
	}
	must(TrainingService.SetExamEnabled(s, id, true))
	home, err := TrainingService.HomeSchedule(s)
	must(err)
	if len(home.Tasks) != 1 || !home.Tasks[0].Scheduled {
		t.Fatal(home)
	}
	if err := TrainingService.StartLearnerExam(s, id, 1); err == nil {
		t.Fatal("scheduled exam started early")
	}
	e := s.Q.Exam
	_, err = e.Where(e.ID.Eq(id)).UpdateSimple(e.StartAt.Value(time.Now().Add(-time.Minute)))
	must(err)
	home, err = TrainingService.HomeSchedule(s)
	must(err)
	if len(home.Tasks) != 1 || home.Tasks[0].Scheduled {
		t.Fatal(home)
	}
	s.ExamWindow = "85f8081b-a66e-4e04-bfeb-d3bd36fdd5a8"
	must(TrainingService.StartLearnerExam(s, id, 1))
	home, err = TrainingService.HomeSchedule(s)
	must(err)
	if len(home.Tasks) != 1 || home.Tasks[0].AttemptID == "" || !home.Records {
		t.Fatal(home)
	}
	detail, err := TrainingService.LearnerExam(s, id)
	must(err)
	if detail.Active == nil || len(detail.Active.Items) != 1 ||
		detail.Active.Items[0].Stem.Text() != "原题" || detail.Active.Items[0].Points != 3 {
		t.Fatalf("fixed paper did not use the published snapshot: %+v", detail.Active)
	}
}

func TestExamMatchingReallocatesSharedCandidates(t *testing.T) {
	_, matched := matchExamGroups([][]uint64{{1, 2, 3}, {1, 2}, {3, 4}}, []int{1, 2, 1})
	if matched[0] != 1 || matched[1] != 2 || matched[2] != 1 {
		t.Fatalf("expected all four seats to be filled: %v", matched)
	}
}

func TestExamIntegrityValidation(t *testing.T) {
	fixed, random := enums.ExamRuleTypeFixedPaper, enums.ExamRuleTypeRandomRules
	policy := dto.ExamIntegrity{ShuffleQuestions: true}
	if validateIntegrity(policy, &fixed) != nil || validateIntegrity(policy, &random) == nil {
		t.Fatal("only fixed papers may shuffle question order")
	}
	for _, tc := range []struct {
		seconds, limit int
		action         string
		valid          bool
	}{
		{1, 1, "force", true}, {300, 20, "warn", true},
		{0, 1, "warn", false}, {301, 1, "warn", false}, {5, 0, "warn", false},
		{5, 21, "force", false}, {5, 3, "", false},
	} {
		policy.Switching = &dto.SwitchPolicy{
			Seconds: tc.seconds,
			Limit:   tc.limit,
			Action:  tc.action,
		}
		if err := validateIntegrity(policy, &fixed); (err == nil) != tc.valid {
			t.Errorf("policy %+v: %v", tc, err)
		}
	}
}
