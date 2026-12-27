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

func TestQuestionKnowledgePoints(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(err)
	conn, err := db.DB()
	check(err)
	t.Cleanup(func() { conn.Close() })
	check(db.AutoMigrate(model.Models...))
	tenant.Register(db)

	org := func(code string) uint64 {
		row := model.Organization{Code: code, Name: code}
		check(db.Create(&row).Error)
		return row.ID
	}
	organizationID := org("owner")
	scoped := func(id uint64, user string) *Scope {
		return NewScope(tenant.DB(db, tenant.WithOrganization(context.Background(), id)), user)
	}
	author := scoped(organizationID, "author")
	editor := scoped(organizationID, "editor")
	foreign := scoped(org("foreign"), "other")
	add := func(s *Scope, name string, parent *uint64) uint64 {
		t.Helper()
		check(
			TrainingService.SaveKnowledgePoint(
				s,
				0,
				dto.KnowledgePointInput{Name: name, ParentID: parent},
			),
		)
		q := s.Q.KnowledgePoint
		row, err := q.Where(q.Name.Eq(name)).First()
		check(err)
		return row.ID
	}
	version := func(id uint64) time.Time {
		t.Helper()
		q := author.Q.KnowledgePoint
		row, err := q.Where(q.ID.Eq(id)).First()
		check(err)
		return row.UpdatedAt
	}
	root := add(author, "账号安全", nil)
	child := add(author, "多因素认证", &root)
	other := add(foreign, "其他组织", nil)

	if err := TrainingService.SaveKnowledgePoint(author, 0, dto.KnowledgePointInput{Name: " 账号安全 "}); err == nil {
		t.Fatal("accepted duplicate root name")
	}
	if err := TrainingService.SaveKnowledgePoint(author, root, dto.KnowledgePointInput{UpdatedAt: version(root), Name: "账号安全", ParentID: &child}); err == nil {
		t.Fatal("accepted a cycle")
	}
	if err := TrainingService.DeleteKnowledgePoint(author, root); err == nil {
		t.Fatal("deleted a parent")
	}

	question := dto.Question{
		Kind: qkind.QuestionKindSingleChoice, Stem: questioncontent.FromText("如何处理异常请求？"), Explanation: questioncontent.FromText("上报"),
		AnswerKey: dto.AnswerKey{
			OptionIDs: []uint64{1},
		}, Options: []dto.Choice{{Content: questioncontent.FromText("上报"), ClientID: 1}, {Content: questioncontent.FromText("批准")}},
		KnowledgePointIDs: []uint64{child, other},
	}
	if err := TrainingService.SaveQuestions(author, []dto.Question{question}); err == nil {
		t.Fatal("accepted a point from another tenant")
	}
	rows, err := TrainingService.Questions(author)
	check(err)
	if len(rows) != 0 {
		t.Fatal("invalid classification left a partially created question")
	}

	question.KnowledgePointIDs = []uint64{child, root, child}
	check(TrainingService.SaveQuestions(author, []dto.Question{question}))
	rows, err = TrainingService.FilterQuestions(author, qkind.QuestionKindSingleChoice, root)
	check(err)
	if len(rows) != 1 || !slices.Equal(rows[0].KnowledgePointIDs, []uint64{root, child}) {
		t.Fatalf("unexpected subtree result: %+v", rows)
	}
	if err := TrainingService.DeleteKnowledgePoint(author, child); err == nil {
		t.Fatal("deleted a referenced point")
	}
	question = rows[0]
	question.KnowledgePointIDs = []uint64{child}
	check(TrainingService.SaveQuestions(editor, []dto.Question{question}))
	q := editor.Q.QuestionKnowledgePoint
	link, err := q.Where(q.QuestionID.Eq(question.ID)).First()
	check(err)
	if link.CreatedBy != "author" || link.UpdatedBy != "author" ||
		!link.CreatedAt.Equal(link.UpdatedAt) {
		t.Fatalf("retained link audit was modified: %+v", link)
	}
	rows, err = TrainingService.FilterQuestions(author, "", root)
	check(err)
	if len(rows) != 1 || !slices.Equal(rows[0].KnowledgePointIDs, []uint64{child}) {
		t.Fatalf("parent filter did not include descendant: %+v", rows)
	}

	before := version(child)
	check(
		TrainingService.SaveKnowledgePoint(editor,
			child,
			dto.KnowledgePointInput{UpdatedAt: before, Name: "登录验证", SortOrder: ptr(int32(2))},
		),
	)
	if err := TrainingService.SaveKnowledgePoint(author, child, dto.KnowledgePointInput{
		UpdatedAt: before, Name: "多因素认证", ParentID: &root, Description: ptr("旧页面修改"),
	}); err == nil {
		t.Fatal("stale edit overwrote a renamed and moved knowledge point")
	}
	points, err := TrainingService.KnowledgePoints(author)
	check(err)
	if len(points) != 2 || points[1].ID != child || points[1].Name != "登录验证" ||
		points[1].ParentID != nil ||
		points[1].CreatedBy != "author" ||
		points[1].UpdatedBy != "editor" {
		t.Fatalf("unexpected knowledge point after move: %+v", points)
	}
	question = rows[0]
	question.KnowledgePointIDs = nil
	check(TrainingService.SaveQuestions(editor, []dto.Question{question}))
	rows, err = TrainingService.Questions(author)
	check(err)
	if len(rows) != 1 || !slices.Equal(rows[0].KnowledgePointIDs, []uint64{child}) {
		t.Fatalf("legacy save lost classification: %+v", rows)
	}
	question = rows[0]
	question.KnowledgePointIDs = []uint64{}
	check(TrainingService.SaveQuestions(editor, []dto.Question{question}))
	check(TrainingService.DeleteKnowledgePoint(author, child))

	third := add(author, "台账", nil)
	fourth := add(author, "回访", nil)
	check(TrainingService.SaveKnowledgePoint(editor, third, dto.KnowledgePointInput{
		UpdatedAt: version(third), Name: "台账", Description: ptr("  登记与留档  "),
	}))
	check(
		TrainingService.MoveKnowledgePoint(
			editor,
			fourth,
			dto.TreeMove{TargetID: root, Placement: "before"},
		),
	)
	check(
		TrainingService.MoveKnowledgePoint(
			editor,
			third,
			dto.TreeMove{TargetID: root, Placement: "inside"},
		),
	)
	points, err = TrainingService.KnowledgePoints(author)
	check(err)
	var rootIDs []uint64
	var moved dto.KnowledgePoint
	for _, point := range points {
		if point.ParentID == nil {
			rootIDs = append(rootIDs, point.ID)
		}
		if point.ID == third {
			moved = point
		}
	}
	if !slices.Equal(rootIDs, []uint64{fourth, root}) || moved.ParentID == nil ||
		*moved.ParentID != root ||
		moved.Description != "登记与留档" ||
		moved.CreatedBy != "author" ||
		moved.UpdatedBy != "editor" {
		t.Fatalf("unexpected order or metadata after moves: %+v", points)
	}
	if err := TrainingService.MoveKnowledgePoint(editor, root, dto.TreeMove{TargetID: third, Placement: "inside"}); err == nil {
		t.Fatal("dragging a parent into its descendant succeeded")
	}
	if err := TrainingService.MoveKnowledgePoint(editor, third, dto.TreeMove{TargetID: other, Placement: "after"}); err == nil {
		t.Fatal("dragging to another tenant succeeded")
	}
	add(author, "台账", nil)
	if err := TrainingService.MoveKnowledgePoint(editor, third, dto.TreeMove{TargetID: root, Placement: "after"}); err == nil {
		t.Fatal("dragging into a duplicate sibling name succeeded")
	}
	check(TrainingService.SaveKnowledgePoint(editor, third, dto.KnowledgePointInput{
		UpdatedAt: moved.UpdatedAt, Name: "台账明细", ParentID: &root,
	}))
	check(
		TrainingService.MoveKnowledgePoint(
			editor,
			third,
			dto.TreeMove{TargetID: root, Placement: "after"},
		),
	)
	points, err = TrainingService.KnowledgePoints(author)
	check(err)
	if points[2].ID != third || points[2].ParentID != nil || points[2].Description != "登记与留档" {
		t.Fatalf("unexpected promotion after move: %+v", points)
	}

}
