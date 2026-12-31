package task

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestQuestionImportWorkflow(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, e := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(e)
	conn, e := db.DB()
	must(e)
	defer conn.Close()
	must(db.AutoMigrate(model.Models...))
	tenant.Register(db)
	config.SetCurrent(
		&config.Config{
			AppEnv:  "test",
			Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
		},
	)
	org := model.Organization{Name: "测试", Code: "test"}
	must(db.Create(&org).Error)
	must(entitlement.Provision(db, org.ID, 0))
	ctx := tenant.WithOrganization(context.Background(), org.ID)
	scoped := tenant.DB(db, ctx)
	q := repositories.Use(scoped)
	u := model.User{Username: new("worker")}
	must(q.User.Create(&u))
	role := model.Role{RoleType: enums.RoleTypeOrgAdmin}
	must(q.Role.Create(&role))
	must(q.UserRole.Create(&model.UserRole{UserID: u.ID, RoleID: role.ID}))
	submit := func(rows [][]string, key string) uint64 {
		b, e := Workbook(Questions, rows, false)
		must(e)
		id, e := Submit(scoped, Questions, u.ID, key, "试题.xlsx", "{}", b)
		must(e)
		again, e := Submit(scoped, Questions, u.ID, key, "试题.xlsx", "{}", b)
		must(e)
		if id != again {
			t.Fatal("duplicated submission")
		}
		must(Execute(context.Background(), db))
		return id
	}
	root := model.KnowledgePoint{Name: "安全"}
	must(q.KnowledgePoint.Create(&root))
	child := model.KnowledgePoint{Name: "消防", ParentID: &root.ID}
	must(q.KnowledgePoint.Create(&child))
	valid := []string{"多选", "第一题", "AB", "说明", "安全；安全/消防", "甲", "乙"}
	bad := []string{"判断", "第二题", "C", "说明", "", "是", "否"}
	id := submit([][]string{valid, bad, valid}, uuid.NewString())
	got, e := q.ImportTask.Where(q.ImportTask.ID.Eq(id)).First()
	must(e)
	if got.Status != "completed" || got.SuccessCount != 1 || got.FailureCount != 2 {
		t.Fatalf("%+v", got)
	}
	question, e := q.Question.Where(q.Question.Stem.Eq(string(questioncontent.FromText("第一题")))).
		First()
	must(e)
	if question.Kind != "multiple_choice" {
		t.Fatalf("expected an English kind for the imported question, got %q", question.Kind)
	}
	links, e := q.QuestionKnowledgePoint.Count()
	must(e)
	if links != 2 {
		t.Fatalf("expected two knowledge point links, got %d", links)
	}
	history, e := ListImports(scoped, Questions, u.ID)
	must(e)
	if len(history) != 1 || history[0].ID != id || history[0].Failed != 2 || history[0].Expired {
		t.Fatal(history)
	}
	other := uuid.NewString()
	foreign, e := ListImports(scoped, Questions, other)
	must(e)
	if foreign == nil || len(foreign) != 0 {
		t.Fatal(foreign)
	}
	if _, err := Report(scoped, Questions, other, id); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("another user's report: %v", err)
	}
	report, e := Report(scoped, Questions, u.ID, id)
	must(e)
	sheet, e := parse(report, Questions)
	must(e)
	if len(sheet.Rows) != 2 || sheet.Rows[0].Values[1] != "第二题" {
		t.Fatal(sheet)
	}
	// Reclaim a job interrupted after row commits but before its terminal update.
	_, e = q.ImportTask.Where(q.ImportTask.ID.Eq(id)).
		UpdateSimple(q.ImportTask.Status.Value("running"), q.ImportTask.NextRunAt.Value(time.Now().Add(-time.Minute)))
	must(e)
	must(Execute(context.Background(), db))
	recovered, e := q.ImportTask.Where(q.ImportTask.ID.Eq(id)).First()
	must(e)
	if recovered.AttemptCount != 2 || recovered.SuccessCount != 1 || recovered.FailureCount != 2 {
		t.Fatal(recovered)
	}
	_, e = q.ImportTask.Where(q.ImportTask.ID.Eq(id)).
		UpdateSimple(q.ImportTask.ExpiresAt.Value(time.Now().Add(-time.Hour)))
	must(e)
	history, e = ListImports(scoped, Questions, u.ID)
	must(e)
	if len(history) != 1 || !history[0].Expired {
		t.Fatal(history)
	}
	var expired *httpx.CodeError
	if _, err := Report(scoped, Questions, u.ID, id); !errors.As(err, &expired) ||
		expired.Code != httpx.CodeNotFound {
		t.Fatalf("expired report: %v", err)
	}
	must(Cleanup(context.Background(), db))
	records, e := q.ImportTaskItem.Where(q.ImportTaskItem.TaskID.Eq(id)).Count()
	must(e)
	if records != 0 {
		t.Fatal("expired details remain")
	}
	fixed := sheet.Rows[0].Values
	fixed[2] = "B"
	submit([][]string{fixed}, uuid.NewString())
	n, e := q.Question.Count()
	must(e)
	if n != 2 {
		t.Fatal(n)
	}
	atomic := Questions
	atomic.Mode = "atomic"
	key := uuid.NewString()
	b, e := Workbook(Questions, [][]string{{"单选", "第三题", "A", "说明", "", "甲", "乙"}, bad}, false)
	must(e)
	id, e = Submit(scoped, atomic, u.ID, key, "整批.xlsx", "{}", b)
	must(e)
	must(Execute(context.Background(), db))
	got, e = q.ImportTask.Where(q.ImportTask.ID.Eq(id)).First()
	must(e)
	n, e = q.Question.Count()
	must(e)
	if n != 2 || got.SuccessCount != 0 || got.FailureCount != 1 {
		t.Fatal(n, got)
	}

	t.Run("optional answers and explanations", func(t *testing.T) {
		rows := [][]string{
			{"单选", "无答案单选", "", "", "", "甲", "乙"},
			{"多选", "无答案多选", "", "", "", "丙", "丁"},
			{"判断", "无答案判断", "", "", "", "正确", "错误"},
			{"问答", "无评分要点问答"},
			{"多选", "无效的多选答案", "A", "", "", "甲", "乙"},
			{"判断", "不存在的答案", "C", "", "", "正确", "错误"},
		}
		id := submit(rows, uuid.NewString())
		task, err := q.ImportTask.Where(q.ImportTask.ID.Eq(id)).First()
		must(err)
		if task.SuccessCount != 4 || task.FailureCount != 2 {
			t.Fatalf("optional workbook fields: %+v", task)
		}
	})
	t.Run("essay and previous template", func(t *testing.T) {
		essay := make([]string, len(Questions.Headers))
		copy(essay, []string{"问答", "交接班应记录什么？", "责任人和截止时间"})
		essay[gradingNotesColumn] = "两项各占一半"
		id := submit([][]string{essay}, uuid.NewString())
		record, err := q.ImportTask.Where(q.ImportTask.ID.Eq(id)).First()
		must(err)
		if record.SuccessCount != 1 {
			t.Fatalf("essay import failed: %+v", record)
		}
		row, err := q.Question.Where(q.Question.Stem.Eq(string(questioncontent.FromText(essay[1])))).
			First()
		must(err)
		if questioncontent.Document(row.GradingNotes).Text() != essay[gradingNotesColumn] ||
			questioncontent.Document(row.AnswerKey.Reference).Text() != essay[2] {
			t.Fatal("essay answer or criteria lost in import")
		}
		old := Questions
		old.Headers = old.Headers[:gradingNotesColumn]
		bytes, err := Workbook(old, [][]string{valid}, true)
		must(err)
		parsed, err := parse(bytes, Questions)
		must(err)
		if parsed.Rows[0].Values[5] != valid[5] || parsed.Rows[0].Values[gradingNotesColumn] != "" {
			t.Fatal("legacy columns shifted")
		}
	})
}

func TestQuestionWorkbookValidationXML(t *testing.T) {
	for _, report := range []bool{false, true} {
		data, err := Workbook(Questions, nil, report)
		if err != nil {
			t.Fatal(err)
		}
		book, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		sheet, err := book.Open("xl/worksheets/sheet1.xml")
		if err != nil {
			t.Fatal(err)
		}
		var content struct {
			Formulas []string `xml:"dataValidations>dataValidation>formula1"`
		}
		err = xml.NewDecoder(sheet).Decode(&content)
		sheet.Close()
		if err != nil {
			t.Fatal(err)
		}
		if len(content.Formulas) != 2 || !strings.Contains(content.Formulas[1], "<=26") {
			t.Fatalf("invalid validation formulas: %v", content.Formulas)
		}
	}
}
