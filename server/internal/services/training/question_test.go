package training

import (
	"context"
	"slices"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

func TestQuestionTenantScopeAndCurrentGrading(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.AutoMigrate(model.Models...); err != nil {
		t.Fatal(err)
	}
	tenant.Register(db)
	service := func(org uint64) *Scope {
		return NewScope(tenant.DB(db, tenant.WithOrganization(context.Background(), org)), "author")
	}
	org := model.Organization{Code: "test-authoring", Name: "题库测试"}
	if err := db.Create(&org).Error; err != nil {
		t.Fatal(err)
	}
	owner := service(org.ID)
	q := dto.Question{
		Kind:        qkind.QuestionKindMultipleChoice,
		Stem:        questioncontent.FromText("选择适用项"),
		Explanation: questioncontent.FromText("按指南执行"),
		AnswerKey:   dto.AnswerKey{OptionIDs: []uint64{1, 2}}, Options: []dto.Choice{
			{Content: questioncontent.FromText("甲"), ClientID: 1},
			{Content: questioncontent.FromText("乙"), ClientID: 2},
			{Content: questioncontent.FromText("丙")},
		},
	}
	if err := TrainingService.SaveQuestions(owner, []dto.Question{q}); err != nil {
		t.Fatal(err)
	}
	visible, err := TrainingService.Questions(owner)
	if err != nil || len(visible) != 1 {
		t.Fatalf("question list: %v %v", visible, err)
	}
	original := visible[0]
	id, err := uuid.Parse(original.ID)
	if err != nil || id.Version() != 7 || id.Variant() != uuid.RFC4122 {
		t.Fatalf("expected UUIDv7, got %q", original.ID)
	}
	foreign, err := TrainingService.Questions(service(org.ID + 1))
	if err != nil || len(foreign) != 0 {
		t.Fatalf("foreign pool: %v %v", foreign, err)
	}
	added := q
	added.Stem = questioncontent.FromText("选择适用项 100%")
	if err := TrainingService.SaveQuestions(owner, []dto.Question{added}); err != nil {
		t.Fatal(err)
	}
	paged, err := TrainingService.PageQuestions(
		owner,
		dto.PageQuery{Page: 2, PageSize: 1},
		q.Kind,
		0,
		"选择适用项",
	)
	if err != nil || paged.Total != 2 || len(paged.Items) != 1 || paged.Items[0].ID != original.ID {
		t.Fatalf("second page: %+v, %v", paged, err)
	}
	paged, err = TrainingService.PageQuestions(
		owner,
		dto.PageQuery{Page: 1, PageSize: 10},
		q.Kind,
		0,
		"%",
	)
	if err != nil || paged.Total != 1 || len(paged.Items) != 1 ||
		paged.Items[0].Stem != added.Stem {
		t.Fatalf("literal percent search: %+v, %v", paged, err)
	}
	if err := TrainingService.SavePaper(owner, dto.Material{
		NamedItem: dto.NamedItem{Name: "历史试卷"},
		Items:     []dto.MaterialItem{{QuestionID: original.ID, Points: 10}},
	}); err != nil {
		t.Fatal(err)
	}
	q.ID = original.ID
	q.UpdatedAt = original.UpdatedAt
	for i := range q.Options {
		q.Options[i].ClientID = 0
		q.Options[i].ID = original.Options[i].ID
	}
	q.AnswerKey.OptionIDs = []uint64{q.Options[1].ID, q.Options[2].ID}
	q.Options[0].Content = questioncontent.FromText("修订选项")

	if err := TrainingService.SaveQuestions(owner, []dto.Question{q}); err != nil {
		t.Fatal(err)
	}
	papers, err := TrainingService.Papers(owner, dto.PageQuery{Page: 1, PageSize: 10}, "")
	if err != nil || len(papers.Items) != 1 || len(papers.Items[0].Items) != 1 {
		t.Fatalf("paper list: %+v, %v", papers, err)
	}
	if item := papers.Items[0].Items[0]; item.Kind != "" || len(item.Options) != 0 {
		t.Fatalf("unexpected question details in paper list: %+v", item)
	}
	paper, err := TrainingService.Paper(owner, papers.Items[0].ID, false)
	if err != nil || len(paper.Items) != 1 {
		t.Fatalf("paper detail: %+v, %v", paper, err)
	}
	item := paper.Items[0]
	if item.QuestionID != original.ID || item.Kind != original.Kind ||
		len(item.Options) != len(original.Options) {
		t.Fatalf("paper question: %+v", item)
	}
	for i, option := range item.Options {
		if option.ID != original.Options[i].ID || option.Content != q.Options[i].Content ||
			len(item.AnswerKey.OptionIDs) != 0 {
			t.Fatalf("paper option %d: %+v", i, option)
		}
	}
	withAnswers, err := TrainingService.Paper(owner, papers.Items[0].ID, true)
	if err != nil {
		t.Fatal(err)
	}
	for i, option := range withAnswers.Items[0].Options {
		if slices.Contains(withAnswers.Items[0].AnswerKey.OptionIDs, option.ID) != (i > 0) {
			t.Fatalf("expected current answer for option %d: %+v", i, option)
		}
	}

	// Reorder existing choices and add a correct choice with a request-local ID.
	edited, err := TrainingService.QuestionSource(owner, original.ID)
	if err != nil {
		t.Fatal(err)
	}
	retained := edited.Options[1]
	const temporaryID = 1000
	edited.Options = []dto.Choice{
		{ClientID: temporaryID, Content: questioncontent.FromText("新增选项")},
		retained,
	}
	edited.AnswerKey.OptionIDs = []uint64{temporaryID, retained.ID}
	if err := TrainingService.SaveQuestions(owner, []dto.Question{edited}); err != nil {
		t.Fatal(err)
	}
	stored, err := TrainingService.QuestionSource(owner, original.ID)
	if err != nil {
		t.Fatal(err)
	}
	expected := []uint64{stored.Options[0].ID, retained.ID}
	slices.Sort(expected)
	if stored.Options[0].ID == temporaryID || stored.Options[1].ID != retained.ID ||
		!slices.Equal(stored.AnswerKey.OptionIDs, expected) {
		t.Fatal("edited answer key did not resolve the new option ID", stored)
	}
	stored.AnswerKey.OptionIDs = []uint64{temporaryID, retained.ID}
	if err := TrainingService.SaveQuestions(owner, []dto.Question{stored}); err == nil {
		t.Fatal("accepted a stale option reference")
	}
}
