package training

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

func TestPracticeDynamicEligibilityAndAttempts(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(err)
	conn, err := db.DB()
	must(err)
	t.Cleanup(func() { conn.Close() })
	must(db.AutoMigrate(model.Models...))
	tenant.Register(db)
	org := uint64(17)
	must(db.Create(&model.Organization{ID: org, Code: "qa", Name: "QA"}).Error)
	ctx := tenant.WithOrganization(context.Background(), org)
	s := New(tenant.DB(db, ctx), "author")
	d := model.Department{Name: "客服"}
	must(s.Q.Department.Create(&d))
	u := model.User{Username: "learner", PasswordHash: "test"}
	must(s.Q.User.Create(&u))
	learner := New(s.DB, u.ID)
	question := dto.Question{
		Kind:        qkind.QuestionKindSingleChoice,
		Stem:        questioncontent.FromText("保存位置"),
		Explanation: questioncontent.FromText("统一归档"),
		AnswerKey: dto.AnswerKey{
			OptionIDs: []uint64{1},
		}, Options: []dto.Choice{{Content: questioncontent.FromText("档案库"), ClientID: 1}, {Content: questioncontent.FromText("临时文件")}},
	}
	must(s.SaveQuestions([]dto.Question{question}))
	questions, err := s.Questions()
	must(err)
	q := questions[0]
	input := dto.PracticeInput{
		Title:       "练习",
		QuestionIDs: []string{q.ID},
		Audience:    dto.Audience{Departments: []uint64{d.ID}},
	}
	id, err := s.SavePractice(0, input)
	must(err)
	draft, err := s.PracticeDetail(id, false)
	must(err)
	input.UpdatedAt = &draft.UpdatedAt
	input.Publish = true
	_, err = s.SavePractice(id, input)
	must(err)
	page := dto.PageQuery{Page: 1, PageSize: 10}
	list, err := learner.PracticeList(page, true)
	must(err)
	if list.Total != 0 {
		t.Fatal("visible outside department")
	}
	home, err := learner.HomeSchedule()
	must(err)
	if len(home.Tasks) != 0 || home.Records {
		t.Fatal(home)
	}
	if _, err := learner.StudyPractice(id); err == nil {
		t.Fatal("outsider viewed the answer key")
	}
	if err := learner.StartPractice(id); err == nil {
		t.Fatal("outsider started")
	}
	user := s.Q.User
	_, err = user.Where(user.ID.Eq(u.ID)).UpdateSimple(user.DepartmentID.Value(d.ID))
	must(err)
	people, err := s.PracticePeople(page, "learner")
	must(err)
	if people.Total != 1 || len(people.Items) != 1 || people.Items[0].ID != u.ID ||
		people.Items[0].DepartmentID == nil || *people.Items[0].DepartmentID != d.ID {
		t.Fatalf("expected the eligible learner with their current department, got %+v", people)
	}
	list, err = learner.PracticeList(page, true)
	must(err)
	if list.Total != 1 || list.Items[0].Started {
		t.Fatal(list)
	}
	if _, err := learner.StudyPractice(id); err == nil {
		t.Fatal("answer key visible with study mode disabled")
	}
	published, err := s.PracticeDetail(id, false)
	must(err)
	input.UpdatedAt = &published.UpdatedAt
	input.AllowStudy = ptr(true)
	_, err = s.SavePractice(id, input)
	must(err)
	study, err := learner.StudyPractice(id)
	must(err)
	home, err = learner.HomeSchedule()
	must(err)
	if len(home.Tasks) != 1 || home.Tasks[0].Started || home.Records {
		t.Fatal(home)
	}
	if !study.AllowStudy || study.Started || study.Answered != 0 || len(study.Items) != 1 {
		t.Fatal(study)
	}
	if item := study.Items[0]; item.Explanation != question.Explanation ||
		!slices.Contains(item.AnswerKey.OptionIDs, item.Options[0].ID) {
		t.Fatal("study mode did not expose the answer key")
	}
	input.AllowStudy = nil // Older editors may omit the setting.
	n, err := s.Q.PracticeProgress.Count()
	must(err)
	if n != 0 {
		t.Fatal("eager progress")
	}
	must(learner.StartPractice(id))
	must(learner.StartPractice(id))
	home, err = learner.HomeSchedule()
	must(err)
	if len(home.Tasks) != 1 || !home.Tasks[0].Started || !home.Records {
		t.Fatal(home)
	}
	active, err := learner.LearnerPractices(page, dto.LearnerTaskActive)
	must(err)
	other, err := learner.LearnerPractices(page, dto.LearnerTaskOther)
	must(err)
	if active.Total != 1 || active.Items[0].ID != id || other.Total != 0 {
		t.Fatalf("unexpected learner practice groups: active=%+v other=%+v", active, other)
	}

	detail, err := learner.PracticeDetail(id, true)
	must(err)
	item := detail.Items[0]
	if item.Explanation != "" || len(item.AnswerKey.OptionIDs) > 0 {
		t.Fatal("unanswered question exposed key")
	}
	submission := dto.PracticeSubmission{
		ItemID:    item.ItemID,
		AttemptNo: 1,
		Answer:    &dto.Answer{OptionIDs: []uint64{q.Options[1].ID}},
	}
	must(learner.SubmitPractice(id, submission))
	must(learner.SubmitPractice(id, submission))
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if !detail.Completed || detail.Answered != 1 || detail.Correct != 0 ||
		detail.Items[0].Explanation == "" {
		t.Fatal(detail)
	}
	active, err = learner.LearnerPractices(page, dto.LearnerTaskActive)
	must(err)
	other, err = learner.LearnerPractices(page, dto.LearnerTaskOther)
	must(err)
	if active.Total != 0 || other.Total != 1 || other.Items[0].ID != id {
		t.Fatalf("completed practice should move groups: active=%+v other=%+v", active, other)
	}

	home, err = learner.HomeSchedule()
	must(err)
	if len(home.Tasks) != 0 || !home.Records {
		t.Fatal(home)
	}
	submission.AttemptNo = 2
	submission.Answer.OptionIDs = []uint64{q.Options[0].ID}
	must(learner.SubmitPractice(id, submission))
	_, err = user.Where(user.ID.Eq(u.ID)).UpdateSimple(user.DepartmentID.Null())
	must(err)
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if detail.CanAnswer || detail.Correct != 0 || !*detail.Items[0].Latest.Correct {
		t.Fatal(detail)
	}
	submission.AttemptNo++
	if learner.SubmitPractice(id, submission) == nil {
		t.Fatal("transfer still permits writing")
	}
	roster, err := s.PracticeRoster(id, page)
	must(err)
	if roster.Total != 1 || roster.Items[0].Eligible || roster.Items[0].ID != u.ID {
		t.Fatal(roster)
	}
	must(s.InvitePractice(id, dto.Audience{Users: []string{u.ID}, All: true}))
	must(s.InvitePractice(id, dto.Audience{Users: []string{u.ID}}))
	must(learner.SubmitPractice(id, submission))
	// Published edits preserve existing answers and publication time, and recalculate progress.
	published, err = s.PracticeDetail(id, false)
	must(err)
	must(s.SaveQuestions([]dto.Question{question}))
	allQuestions, err := s.Questions()
	must(err)
	var added dto.Question
	for _, candidate := range allQuestions {
		if candidate.ID != q.ID {
			added = candidate
		}
	}
	input.Title = "修改后的练习"
	input.Description = "修改说明"
	input.Publish = false // An API caller cannot turn a published practice back into a draft.
	input.UpdatedAt = &published.UpdatedAt
	input.QuestionIDs = []string{added.ID, q.ID}
	input.Audience = dto.Audience{Users: []string{u.ID}}
	_, err = s.SavePractice(id, input)
	must(err)
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if !detail.AllowStudy || detail.Completed || detail.Answered != 1 || detail.Count != 2 ||
		detail.Items[1].ItemID != item.ItemID ||
		detail.Items[1].Latest.AttemptNo != 3 ||
		!detail.PublishedAt.Equal(*published.PublishedAt) {
		t.Fatal(detail)
	}
	if _, err := s.SavePractice(id, input); err == nil {
		t.Fatal("stale edit accepted")
	}
	edited, err := s.PracticeDetail(id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.QuestionIDs = []string{q.ID, added.ID}
	_, err = s.SavePractice(id, input)
	must(err)
	edited, err = s.PracticeDetail(id, false)
	must(err)
	if edited.Items[0].ItemID != item.ItemID {
		t.Fatal("reorder replaced item")
	}
	input.UpdatedAt = &edited.UpdatedAt
	input.QuestionIDs = []string{added.ID}
	_, err = s.SavePractice(id, input)
	must(err)
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if detail.Answered != 0 || detail.Completed || detail.Correct != 0 {
		t.Fatal(detail)
	}
	must(
		learner.SubmitPractice(
			id,
			dto.PracticeSubmission{
				ItemID:    detail.Items[0].ItemID,
				AttemptNo: 1,
				Answer:    &dto.Answer{OptionIDs: []uint64{added.Options[0].ID}},
			},
		),
	)
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if !detail.Completed || detail.Answered != 1 {
		t.Fatal(detail)
	}
	roster, err = s.PracticeRoster(id, page)
	must(err)
	if roster.Items[0].Answered != 1 || roster.Completed != 1 {
		t.Fatal(roster)
	}
	list, err = learner.PracticeList(page, true)
	must(err)
	if list.Items[0].Answered != 1 || !list.Items[0].Completed {
		t.Fatal(list)
	}
	// Restore the original question as a new item for the remaining live-content checks.
	edited, err = s.PracticeDetail(id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.QuestionIDs = []string{q.ID}
	_, err = s.SavePractice(id, input)
	must(err)
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	submission.ItemID = detail.Items[0].ItemID
	submission.AttemptNo = 1
	submission.Answer.OptionIDs = []uint64{q.Options[1].ID}
	must(learner.SubmitPractice(id, submission))
	q.Stem = questioncontent.FromText("修订后的题目")
	q.AnswerKey.OptionIDs = []uint64{q.Options[1].ID}
	must(s.SaveQuestions([]dto.Question{q}))
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if detail.Items[0].Stem != q.Stem || *detail.Items[0].First.Correct ||
		!slices.Contains(detail.Items[0].AnswerKey.OptionIDs, q.Options[1].ID) {
		t.Fatal(detail)
	}
	p := s.Q.Practice
	_, err = p.Where(p.ID.Eq(id)).UpdateSimple(p.DeadlineAt.Value(time.Now().Add(-time.Minute)))
	must(err)
	submission.AttemptNo++
	if learner.SubmitPractice(id, submission) == nil {
		t.Fatal("submitted after deadline")
	}
	if _, err := learner.StudyPractice(id); err == nil {
		t.Fatal("answer key visible after deadline")
	}
	edited, err = s.PracticeDetail(id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.DeadlineAt = nil
	input.Audience = dto.Audience{Departments: []uint64{d.ID}}
	_, err = s.SavePractice(id, input)
	must(err)
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if detail.CanAnswer || detail.Answered != 1 {
		t.Fatal(detail)
	}
	edited, err = s.PracticeDetail(id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.Audience = dto.Audience{Users: []string{u.ID}}
	_, err = s.SavePractice(id, input)
	must(err)
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	if !detail.CanAnswer {
		t.Fatal("expired practice was not reopened")
	}
	edited, err = s.PracticeDetail(id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.AllowStudy = ptr(false)
	_, err = s.SavePractice(id, input)
	must(err)
	if _, err := learner.StudyPractice(id); err == nil {
		t.Fatal("answer key visible after study mode was disabled")
	}
	t.Run("restart clears answers and preserves first completed score", func(t *testing.T) {
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		roundInput := dto.PracticeInput{
			Title: "多轮练习", QuestionIDs: []string{q.ID, added.ID},
			Audience: dto.Audience{Users: []string{u.ID}}, Publish: true,
		}
		id, err := s.SavePractice(0, roundInput)
		must(err)
		must(learner.StartPractice(id))
		first, err := learner.PracticeDetail(id, true)
		must(err)
		initialRoster, err := s.PracticeRoster(id, page)
		must(err)
		startedAt := initialRoster.Items[0].StartedAt
		if startedAt == nil {
			t.Fatal("missing original start time")
		}
		one, two := first.Items[0], first.Items[1]
		wrong := dto.PracticeSubmission{
			Round:     1,
			ItemID:    one.ItemID,
			AttemptNo: 1,
			Answer:    &dto.Answer{OptionIDs: []uint64{q.Options[0].ID}},
		}
		must(learner.SubmitPractice(id, wrong))
		must(learner.RestartPractice(id, 1))
		must(learner.RestartPractice(id, 1))
		if err := learner.SubmitPractice(id, wrong); err == nil {
			t.Fatal("an old tab wrote into the new round")
		}
		second, err := learner.PracticeDetail(id, true)
		must(err)
		if second.Round != 2 || second.Answered != 0 || second.Items[0].First != nil ||
			second.Items[0].Latest != nil ||
			len(second.Items[0].AnswerKey.OptionIDs) > 0 {
			t.Fatal(second)
		}
		wrong.Round = 2
		must(learner.SubmitPractice(id, wrong))
		must(learner.SubmitPractice(id, dto.PracticeSubmission{
			Round: 2, ItemID: two.ItemID, AttemptNo: 1, Answer: &dto.Answer{OptionIDs: []uint64{added.Options[0].ID}},
		}))
		must(learner.RestartPractice(id, 2))
		third, err := learner.PracticeDetail(id, true)
		must(err)
		if third.Round != 3 || third.Completed || third.Answered != 0 {
			t.Fatal(third)
		}
		roster, err := s.PracticeRoster(id, page)
		must(err)
		member := roster.Items[0]
		if roster.Completed != 1 || roster.InProgress != 0 || member.Answered != 2 ||
			member.Correct != 1 || member.StartedAt == nil || member.CompletedAt == nil || !member.StartedAt.Equal(*startedAt) || member.StartedAt.After(*member.CompletedAt) {
			t.Fatal(roster)
		}
		p := s.Q.Practice
		_, err = p.Where(p.ID.Eq(id)).UpdateSimple(p.DeadlineAt.Value(time.Now().Add(-time.Minute)))
		must(err)
		if err := learner.RestartPractice(id, 3); err == nil {
			t.Fatal("restarted after deadline")
		}
	})
	foreign := New(tenant.DB(db, tenant.WithOrganization(context.Background(), org+1)), u.ID)
	if _, err := foreign.PracticeDetail(id, true); err == nil {
		t.Fatal("foreign practice visible")
	}
}

func TestEssayPracticeSelfAssessment(t *testing.T) {
	must := mustSucceed(t)
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(err)
	sqlDB, err := db.DB()
	must(err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	must(db.AutoMigrate(model.Models...))
	tenant.Register(db)
	org := model.Organization{Code: "essay-practice", Name: "问答练习"}
	must(db.Create(&org).Error)
	service := New(tenant.DB(db, tenant.WithOrganization(t.Context(), org.ID)), "author")
	user := model.User{Username: "learner", PasswordHash: "unused"}
	must(service.Q.User.Create(&user))
	learner := New(service.DB, user.ID)

	essay := dto.Question{
		Kind: qkind.QuestionKindEssay,
		Stem: questioncontent.FromText("如何交接未决事项？"),
	}
	must(service.SaveQuestions([]dto.Question{essay}))
	bank, err := service.Questions()
	must(err)
	essay = bank[0]
	in := dto.PracticeInput{
		Title:       "交接培训",
		QuestionIDs: []string{essay.ID},
		Audience:    dto.Audience{All: true},
		Publish:     true,
		AllowStudy:  ptr(true),
	}
	id, err := service.SavePractice(0, in)
	must(err)
	essay.AnswerKey.Reference = questioncontent.FromText("确认责任人，记录处理进展")
	must(service.SaveQuestions([]dto.Question{essay}))
	must(learner.StartPractice(id))
	detail, err := learner.PracticeDetail(id, true)
	must(err)
	item := detail.Items[0]
	if item.AnswerKey.Reference != "" || item.GradingNotes != "" {
		t.Fatal("answer key visible before submission")
	}
	study, err := learner.StudyPractice(id)
	must(err)
	if study.Items[0].AnswerKey.Reference == "" || study.Items[0].GradingNotes != "" ||
		study.Answered != 0 {
		t.Fatal("unexpected study projection")
	}
	answer := dto.PracticeSubmission{
		ItemID:    item.ItemID,
		Round:     1,
		AttemptNo: 1,
		Answer:    &dto.Answer{Text: ptr("  ")},
	}
	if learner.SubmitPractice(id, answer) == nil {
		t.Fatal("accepted empty answer")
	}
	answer.Answer.Text = ptr("负责跟进。\n补齐记录。")
	must(learner.SubmitPractice(id, answer))
	must(learner.SubmitPractice(id, answer))
	detail, err = learner.PracticeDetail(id, true)
	must(err)
	result := detail.Items[0]
	if !detail.Completed || detail.Answered != 1 || detail.Correct != 0 || result.First == nil ||
		result.First.Correct != nil ||
		result.Latest.Answer.TextValue() != *answer.Answer.Text ||
		result.AnswerKey.Reference == "" ||
		result.GradingNotes != "" {
		t.Fatal("incorrect self-assessment result")
	}
	answer.Answer.Text = ptr("不同的答案")
	if learner.SubmitPractice(id, answer) == nil {
		t.Fatal("retry replaced submitted answer")
	}
	answer.AttemptNo++
	if learner.SubmitPractice(id, answer) == nil {
		t.Fatal("self-assessed question eligible for mistake retry")
	}
	must(learner.RestartPractice(id, 1))
	roster, err := service.PracticeRoster(id, dto.PageQuery{Page: 1, PageSize: 10})
	must(err)
	if len(roster.Items) != 1 || roster.Items[0].ObjectiveCount != 0 ||
		roster.Items[0].Answered != 1 {
		t.Fatal("incorrect denominator after restart")
	}
}
