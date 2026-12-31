package services

import (
	"context"
	"slices"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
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
	s := NewScope(tenant.DB(db, ctx), "author")
	d := model.Department{Name: "客服"}
	must(s.Q.Department.Create(&d))
	u := model.User{Username: new("learner"), PasswordHash: "test"}
	must(s.Q.User.Create(&u))
	learner := NewScope(s.DB, u.ID)
	question := dto.Question{
		Kind:        qkind.QuestionKindSingleChoice,
		Stem:        questioncontent.FromText("保存位置"),
		Explanation: questioncontent.FromText("统一归档"),
		AnswerKey: dto.AnswerKey{
			OptionIDs: []uint64{1},
		}, Options: []dto.Choice{{Content: questioncontent.FromText("档案库"), ClientID: 1}, {Content: questioncontent.FromText("临时文件")}},
	}
	must(QuestionService.Save(s, []dto.Question{question}))
	questions, err := QuestionService.List(s, "", 0)
	must(err)
	q := questions[0]
	input := dto.PracticeInput{
		Title:       "练习",
		QuestionIDs: []string{q.ID},
		Audience:    dto.Audience{Departments: []uint64{d.ID}},
	}
	id, err := PracticeService.Save(s, 0, input)
	must(err)
	draft, err := PracticeService.Detail(s, id, false)
	must(err)
	input.UpdatedAt = &draft.UpdatedAt
	input.Publish = true
	_, err = PracticeService.Save(s, id, input)
	must(err)
	page := dto.PageQuery{Page: 1, PageSize: 10}
	list, err := PracticeService.List(learner, page, true)
	must(err)
	if list.Total != 0 {
		t.Fatal("visible outside department")
	}
	home, err := LearningService.HomeSchedule(learner)
	must(err)
	if len(home.Tasks) != 0 || home.Records {
		t.Fatal(home)
	}
	if _, err := PracticeService.Study(learner, id); err == nil {
		t.Fatal("outsider viewed the answer key")
	}
	if err := PracticeService.Start(learner, id); err == nil {
		t.Fatal("outsider started")
	}
	user := s.Q.User
	_, err = user.Where(user.ID.Eq(u.ID)).UpdateSimple(user.DepartmentID.Value(d.ID))
	must(err)
	people, err := PracticeService.People(s, page, "learner")
	must(err)
	if people.Total != 1 || len(people.Items) != 1 || people.Items[0].ID != u.ID ||
		people.Items[0].DepartmentID == nil || *people.Items[0].DepartmentID != d.ID {
		t.Fatalf("expected the eligible learner with their current department, got %+v", people)
	}
	list, err = PracticeService.List(learner, page, true)
	must(err)
	if list.Total != 1 || list.Items[0].Started {
		t.Fatal(list)
	}
	if _, err := PracticeService.Study(learner, id); err == nil {
		t.Fatal("answer key visible with study mode disabled")
	}
	published, err := PracticeService.Detail(s, id, false)
	must(err)
	input.UpdatedAt = &published.UpdatedAt
	input.AllowStudy = ptr(true)
	_, err = PracticeService.Save(s, id, input)
	must(err)
	study, err := PracticeService.Study(learner, id)
	must(err)
	home, err = LearningService.HomeSchedule(learner)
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
	must(PracticeService.Start(learner, id))
	must(PracticeService.Start(learner, id))
	home, err = LearningService.HomeSchedule(learner)
	must(err)
	if len(home.Tasks) != 1 || !home.Tasks[0].Started || !home.Records {
		t.Fatal(home)
	}
	active, err := PracticeService.LearnerList(learner, page, dto.LearnerTaskActive)
	must(err)
	other, err := PracticeService.LearnerList(learner, page, dto.LearnerTaskOther)
	must(err)
	if active.Total != 1 || active.Items[0].ID != id || other.Total != 0 {
		t.Fatalf("unexpected learner practice groups: active=%+v other=%+v", active, other)
	}

	detail, err := PracticeService.Detail(learner, id, true)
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
	must(PracticeService.Submit(learner, id, submission))
	must(PracticeService.Submit(learner, id, submission))
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if !detail.Completed || detail.Answered != 1 || detail.Correct != 0 ||
		detail.Items[0].Explanation == "" {
		t.Fatal(detail)
	}
	active, err = PracticeService.LearnerList(learner, page, dto.LearnerTaskActive)
	must(err)
	other, err = PracticeService.LearnerList(learner, page, dto.LearnerTaskOther)
	must(err)
	if active.Total != 0 || other.Total != 1 || other.Items[0].ID != id {
		t.Fatalf("completed practice should move groups: active=%+v other=%+v", active, other)
	}

	home, err = LearningService.HomeSchedule(learner)
	must(err)
	if len(home.Tasks) != 0 || !home.Records {
		t.Fatal(home)
	}
	submission.AttemptNo = 2
	submission.Answer.OptionIDs = []uint64{q.Options[0].ID}
	must(PracticeService.Submit(learner, id, submission))
	_, err = user.Where(user.ID.Eq(u.ID)).UpdateSimple(user.DepartmentID.Null())
	must(err)
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if detail.CanAnswer || detail.Correct != 0 || !*detail.Items[0].Latest.Correct {
		t.Fatal(detail)
	}
	t.Run("独立复习和原练习互不改写", func(t *testing.T) {
		helper := func(collection string, session bool) dto.ReviewList {
			t.Helper()
			list, err := PracticeService.Reviews(learner,
				dto.ReviewFilter{PageQuery: page, Collection: collection},
				session,
			)
			if err != nil {
				t.Fatal(err)
			}
			return list
		}
		outsider := model.User{Username: new("review-outsider"), PasswordHash: "unused"}
		if err := s.Q.User.Create(&outsider); err != nil {
			t.Fatal(err)
		}
		other := NewScope(s.DB, outsider.ID)
		if _, err := PracticeService.ReviewDetail(other, item.ItemID); err == nil {
			t.Fatal("其他学员获取了无权访问的题目")
		}
		if err := PracticeService.UpdateReview(other, item.ItemID, "favorite"); err == nil {
			t.Fatal("允许收藏无权访问的题目")
		}
		foreign := NewScope(
			tenant.DB(db, tenant.WithOrganization(context.Background(), org+1)),
			u.ID,
		)
		if _, err := PracticeService.ReviewDetail(foreign, item.ItemID); err == nil {
			t.Fatal("跨组织读取试题")
		}
		if list := helper("pending", true); len(list.Items) != 1 || list.Items[0].Mistakes != 1 ||
			list.Available != 1 {
			t.Fatal(list)
		}
		for _, action := range []string{"favorite", "master"} {
			if err := PracticeService.UpdateReview(learner, item.ItemID, action); err != nil {
				t.Fatal(err)
			}
		}
		in := dto.ReviewSubmission{
			SubmissionID: "00112233-4455-6677-8899-aabbccddeeff",
			ItemID:       item.ItemID,
			UpdatedAt:    item.UpdatedAt,
			Answer:       submission.Answer,
		}
		if ok, err := PracticeService.SubmitReview(learner, in); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if helper("mastered", false).Total != 1 {
			t.Fatal("丢失掌握标记")
		}
		in.SubmissionID = "00112233-4455-6677-8899-aabbccddeefa"
		in.Answer = &dto.Answer{OptionIDs: []uint64{q.Options[1].ID}}
		for range 2 {
			if ok, err := PracticeService.SubmitReview(learner, in); err != nil || ok {
				t.Fatal(ok, err)
			}
		}
		if list := helper("pending", false); list.Total != 1 || list.Items[0].Mistakes != 2 {
			t.Fatal(list)
		}
		latest, err := PracticeService.ReviewDetail(learner, item.ItemID)
		if err != nil || latest.Mistakes != 2 || latest.Mastered || !latest.Favorite ||
			latest.Latest == nil ||
			!latest.Latest.Review ||
			!latest.Latest.Answer.Equal(in.Answer) {
			t.Fatal(latest, err)
		}
		in.Answer = submission.Answer
		if _, err := PracticeService.SubmitReview(learner, in); err == nil {
			t.Fatal("重复请求不能覆盖上次答案")
		}
		if err := PracticeService.UpdateReview(learner, item.ItemID, "remove"); err != nil {
			t.Fatal(err)
		}
		if helper("all", false).Total != 0 || helper("favorites", false).Total != 1 {
			t.Fatal("移出影响收藏")
		}
		in.SubmissionID = "00112233-4455-6677-8899-aabbccddeefb"
		if ok, err := PracticeService.SubmitReview(learner, in); err != nil || !ok ||
			helper("all", false).Total != 0 {
			t.Fatal("仅收藏的题答对时不应创建错题", err)
		}
		original, err := PracticeService.Detail(learner, id, true)
		if err != nil || original.Items[0].Latest.AttemptNo != 2 ||
			!*original.Items[0].Latest.Correct {
			t.Fatal(original, err)
		}
	})
	submission.AttemptNo++
	if PracticeService.Submit(learner, id, submission) == nil {
		t.Fatal("transfer still permits writing")
	}
	roster, err := PracticeService.Roster(s, id, page)
	must(err)
	if roster.Total != 1 || roster.Items[0].Eligible || roster.Items[0].ID != u.ID {
		t.Fatal(roster)
	}
	must(PracticeService.Invite(s, id, dto.Audience{Users: []string{u.ID}, All: true}))
	must(PracticeService.Invite(s, id, dto.Audience{Users: []string{u.ID}}))
	must(PracticeService.Submit(learner, id, submission))
	// Published edits preserve existing answers and publication time, and recalculate progress.
	published, err = PracticeService.Detail(s, id, false)
	must(err)
	must(QuestionService.Save(s, []dto.Question{question}))
	allQuestions, err := QuestionService.List(s, "", 0)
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
	_, err = PracticeService.Save(s, id, input)
	must(err)
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if !detail.AllowStudy || detail.Completed || detail.Answered != 1 || detail.Count != 2 ||
		detail.Items[1].ItemID != item.ItemID ||
		detail.Items[1].Latest.AttemptNo != 3 ||
		!detail.PublishedAt.Equal(*published.PublishedAt) {
		t.Fatal(detail)
	}
	if _, err := PracticeService.Save(s, id, input); err == nil {
		t.Fatal("stale edit accepted")
	}
	edited, err := PracticeService.Detail(s, id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.QuestionIDs = []string{q.ID, added.ID}
	_, err = PracticeService.Save(s, id, input)
	must(err)
	edited, err = PracticeService.Detail(s, id, false)
	must(err)
	if edited.Items[0].ItemID != item.ItemID {
		t.Fatal("reorder replaced item")
	}
	input.UpdatedAt = &edited.UpdatedAt
	input.QuestionIDs = []string{added.ID}
	_, err = PracticeService.Save(s, id, input)
	must(err)
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if detail.Answered != 0 || detail.Completed || detail.Correct != 0 {
		t.Fatal(detail)
	}
	must(
		PracticeService.Submit(learner,
			id,
			dto.PracticeSubmission{
				ItemID:    detail.Items[0].ItemID,
				AttemptNo: 1,
				Answer:    &dto.Answer{OptionIDs: []uint64{added.Options[0].ID}},
			},
		),
	)
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if !detail.Completed || detail.Answered != 1 {
		t.Fatal(detail)
	}
	roster, err = PracticeService.Roster(s, id, page)
	must(err)
	if roster.Items[0].Answered != 1 || roster.Completed != 1 {
		t.Fatal(roster)
	}
	list, err = PracticeService.List(learner, page, true)
	must(err)
	if list.Items[0].Answered != 1 || !list.Items[0].Completed {
		t.Fatal(list)
	}
	// Restore the original question as a new item for the remaining live-content checks.
	edited, err = PracticeService.Detail(s, id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.QuestionIDs = []string{q.ID}
	_, err = PracticeService.Save(s, id, input)
	must(err)
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	submission.ItemID = detail.Items[0].ItemID
	submission.AttemptNo = 1
	submission.Answer.OptionIDs = []uint64{q.Options[1].ID}
	must(PracticeService.Submit(learner, id, submission))
	q.Stem = questioncontent.FromText("修订后的题目")
	q.AnswerKey.OptionIDs = []uint64{q.Options[1].ID}
	must(QuestionService.Save(s, []dto.Question{q}))
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if detail.Items[0].Stem != q.Stem || *detail.Items[0].First.Correct ||
		!slices.Contains(detail.Items[0].AnswerKey.OptionIDs, q.Options[1].ID) {
		t.Fatal(detail)
	}
	p := s.Q.Practice
	_, err = p.Where(p.ID.Eq(id)).UpdateSimple(p.DeadlineAt.Value(time.Now().Add(-time.Minute)))
	must(err)
	submission.AttemptNo++
	if PracticeService.Submit(learner, id, submission) == nil {
		t.Fatal("submitted after deadline")
	}
	review, err := PracticeService.Reviews(
		learner,
		dto.ReviewFilter{PageQuery: page, Collection: "pending"},
		true,
	)
	must(err)
	if len(review.Items) != 1 || review.Items[0].Mistakes != 1 {
		t.Fatal("未收录移出后再次答错的题目", review)
	}
	afterDeadline := dto.ReviewSubmission{
		ItemID:       submission.ItemID,
		Answer:       submission.Answer,
		UpdatedAt:    detail.Items[0].UpdatedAt,
		SubmissionID: "10000000-0000-4000-8000-000000000001",
	}
	ok, err := PracticeService.SubmitReview(learner, afterDeadline)
	must(err)
	if !ok {
		t.Fatal("截止后应可按当前标准答案独立复习")
	}
	afterDeadline.UpdatedAt = item.UpdatedAt
	if _, err = PracticeService.SubmitReview(learner, afterDeadline); err == nil {
		t.Fatal("接受了旧版本题目")
	}
	if _, err := PracticeService.Study(learner, id); err == nil {
		t.Fatal("answer key visible after deadline")
	}
	edited, err = PracticeService.Detail(s, id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.DeadlineAt = nil
	input.Audience = dto.Audience{Departments: []uint64{d.ID}}
	_, err = PracticeService.Save(s, id, input)
	must(err)
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if detail.CanAnswer || detail.Answered != 1 {
		t.Fatal(detail)
	}
	edited, err = PracticeService.Detail(s, id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.Audience = dto.Audience{Users: []string{u.ID}}
	_, err = PracticeService.Save(s, id, input)
	must(err)
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	if !detail.CanAnswer {
		t.Fatal("expired practice was not reopened")
	}
	edited, err = PracticeService.Detail(s, id, false)
	must(err)
	input.UpdatedAt = &edited.UpdatedAt
	input.AllowStudy = ptr(false)
	_, err = PracticeService.Save(s, id, input)
	must(err)
	if _, err := PracticeService.Study(learner, id); err == nil {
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
		id, err := PracticeService.Save(s, 0, roundInput)
		must(err)
		must(PracticeService.Start(learner, id))
		first, err := PracticeService.Detail(learner, id, true)
		must(err)
		initialRoster, err := PracticeService.Roster(s, id, page)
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
		must(PracticeService.Submit(learner, id, wrong))
		must(PracticeService.Restart(learner, id, 1))
		must(PracticeService.Restart(learner, id, 1))
		if err := PracticeService.Submit(learner, id, wrong); err == nil {
			t.Fatal("an old tab wrote into the new round")
		}
		second, err := PracticeService.Detail(learner, id, true)
		must(err)
		if second.Round != 2 || second.Answered != 0 || second.Items[0].First != nil ||
			second.Items[0].Latest != nil ||
			len(second.Items[0].AnswerKey.OptionIDs) > 0 {
			t.Fatal(second)
		}
		filter := dto.ReviewFilter{PageQuery: page, Collection: "pending", PracticeID: id}
		retained, err := PracticeService.Reviews(learner, filter, false)
		must(err)
		if len(retained.Items) != 1 || retained.Items[0].Submitted || retained.Available != 0 ||
			retained.Items[0].Mistakes != 2 {
			t.Fatal("重开练习应保留历史错误并隐藏未提交题目解析", retained)
		}
		wrong.Round = 2
		must(PracticeService.Submit(learner, id, wrong))
		must(PracticeService.Submit(learner, id, dto.PracticeSubmission{
			Round: 2, ItemID: two.ItemID, AttemptNo: 1, Answer: &dto.Answer{OptionIDs: []uint64{added.Options[0].ID}},
		}))
		before, err := LearningService.Overview(learner)
		must(err)
		must(PracticeService.Restart(learner, id, 2))
		after, err := LearningService.Overview(learner)
		must(err)
		if before.Answered < 3 || after.Answered != before.Answered {
			t.Fatalf("answered before and after restart: %d, %d", before.Answered, after.Answered)
		}
		third, err := PracticeService.Detail(learner, id, true)
		must(err)
		if third.Round != 3 || third.Completed || third.Answered != 0 {
			t.Fatal(third)
		}
		roster, err := PracticeService.Roster(s, id, page)
		must(err)
		member := roster.Items[0]
		if roster.Completed != 1 || roster.InProgress != 0 || member.Answered != 2 ||
			member.Correct != 1 || member.StartedAt == nil || member.CompletedAt == nil || !member.StartedAt.Equal(*startedAt) || member.StartedAt.After(*member.CompletedAt) {
			t.Fatal(roster)
		}
		p := s.Q.Practice
		_, err = p.Where(p.ID.Eq(id)).UpdateSimple(p.DeadlineAt.Value(time.Now().Add(-time.Minute)))
		must(err)
		if err := PracticeService.Restart(learner, id, 3); err == nil {
			t.Fatal("restarted after deadline")
		}
	})
	foreign := NewScope(tenant.DB(db, tenant.WithOrganization(context.Background(), org+1)), u.ID)
	if _, err := PracticeService.Detail(foreign, id, true); err == nil {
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
	service := NewScope(tenant.DB(db, tenant.WithOrganization(t.Context(), org.ID)), "author")
	user := model.User{Username: new("learner"), PasswordHash: "unused"}
	must(service.Q.User.Create(&user))
	learner := NewScope(service.DB, user.ID)

	essay := dto.Question{
		Kind: qkind.QuestionKindEssay,
		Stem: questioncontent.FromText("如何交接未决事项？"),
	}
	must(QuestionService.Save(service, []dto.Question{essay}))
	bank, err := QuestionService.List(service, "", 0)
	must(err)
	essay = bank[0]
	in := dto.PracticeInput{
		Title:       "交接培训",
		QuestionIDs: []string{essay.ID},
		Audience:    dto.Audience{All: true},
		Publish:     true,
		AllowStudy:  ptr(true),
	}
	id, err := PracticeService.Save(service, 0, in)
	must(err)
	essay.AnswerKey.Reference = questioncontent.FromText("确认责任人，记录处理进展")
	must(QuestionService.Save(service, []dto.Question{essay}))
	must(PracticeService.Start(learner, id))
	detail, err := PracticeService.Detail(learner, id, true)
	must(err)
	item := detail.Items[0]
	if item.AnswerKey.Reference != "" || item.GradingNotes != "" {
		t.Fatal("answer key visible before submission")
	}
	study, err := PracticeService.Study(learner, id)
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
	if PracticeService.Submit(learner, id, answer) == nil {
		t.Fatal("accepted empty answer")
	}
	answer.Answer.Text = ptr("负责跟进。\n补齐记录。")
	must(PracticeService.Submit(learner, id, answer))
	must(PracticeService.Submit(learner, id, answer))
	detail, err = PracticeService.Detail(learner, id, true)
	must(err)
	result := detail.Items[0]
	if !detail.Completed || detail.Answered != 1 || detail.Correct != 0 || result.First == nil ||
		result.First.Correct != nil ||
		result.Latest.Answer.TextValue() != *answer.Answer.Text ||
		result.AnswerKey.Reference == "" ||
		result.GradingNotes != "" {
		t.Fatal("incorrect self-assessment result")
	}
	must(PracticeService.UpdateReview(learner, item.ItemID, "favorite"))
	filter := dto.ReviewFilter{
		PageQuery:  dto.PageQuery{Page: 1, PageSize: 10},
		Collection: "favorites",
	}
	favorites, err := PracticeService.Reviews(learner, filter, false)
	must(err)
	if favorites.Total != 1 || favorites.Available != 0 || favorites.Items[0].Mistakes != 0 {
		t.Fatal("自评题应仅可收藏回看", favorites)
	}
	answer.Answer.Text = ptr("不同的答案")
	if PracticeService.Submit(learner, id, answer) == nil {
		t.Fatal("retry replaced submitted answer")
	}
	answer.AttemptNo++
	if PracticeService.Submit(learner, id, answer) == nil {
		t.Fatal("self-assessed question eligible for mistake retry")
	}
	records, err := PracticeService.Records(
		learner,
		dto.PageQuery{Page: 1, PageSize: 10},
		"",
		"",
	)
	must(err)
	if len(records.Items) != 1 || records.Items[0].Answered != 1 || records.Items[0].Graded != 0 {
		t.Fatalf("unexpected self-assessment totals: %+v", records)
	}
	must(PracticeService.Restart(learner, id, 1))
	stats, err := LearningService.Overview(learner)
	must(err)
	if stats.Answered != 1 {
		t.Fatalf("after restart: %+v", stats)
	}
	roster, err := PracticeService.Roster(service, id, dto.PageQuery{Page: 1, PageSize: 10})
	must(err)
	if len(roster.Items) != 1 || roster.Items[0].ObjectiveCount != 0 ||
		roster.Items[0].Answered != 1 {
		t.Fatal("incorrect denominator after restart")
	}
}
