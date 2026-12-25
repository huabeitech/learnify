package migration

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/shared/question/answers"
)

func TestQuestionMistakesSeedOnce(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(err)
	conn, err := db.DB()
	must(err)
	t.Cleanup(func() { conn.Close() })
	must(
		db.AutoMigrate(
			&model.Migration{},
			&model.PracticeAnswer{},
			&model.PracticeProgress{},
			&model.PracticeItem{},
			&model.QuestionMistake{},
		),
	)
	q := repositories.Use(db)
	start := time.Now().UTC().Truncate(time.Second)
	yes, no := true, false
	for i, correct := range []*bool{&no, &no, &yes, nil} {
		id := uint64(i + 1)
		must(
			q.PracticeProgress.Create(
				&model.PracticeProgress{
					ID:             id,
					OrganizationID: 1,
					PracticeID:     id,
					UserID:         "learner",
					StartedAt:      start,
				},
			),
		)
		must(
			q.PracticeItem.Create(
				&model.PracticeItem{
					ID:             id,
					OrganizationID: 1,
					PracticeID:     id,
					QuestionID:     "same",
					Position:       1,
				},
			),
		)
		must(
			q.PracticeAnswer.Create(
				&model.PracticeAnswer{
					OrganizationID: 1,
					PracticeItemID: id,
					ProgressID:     id,
					Answer:         &answers.Response{OptionIDs: []uint64{id}},
					IsCorrect:      correct,
					AttemptNo:      1,
					SubmittedAt:    start.Add(time.Duration(i) * time.Minute),
				},
			),
		)
	}
	must(Migrate(db))
	m := q.QuestionMistake
	rows, err := m.Find()
	must(err)
	if len(rows) != 1 {
		t.Fatalf("同题应合并为一条记录，得到 %d", len(rows))
	}
	row := rows[0]
	if row.WrongCount != 2 || row.PracticeID != 2 || !row.LastCorrect ||
		!row.LastAnswer.Equal(&answers.Response{OptionIDs: []uint64{3}}) ||
		!row.LastWrongAt.Equal(start.Add(time.Minute)) ||
		!row.LastAnsweredAt.Equal(start.Add(2*time.Minute)) ||
		!row.CreatedAt.Equal(start) {
		t.Fatalf("历史错题汇总不正确 %+v", row)
	}
	_, err = m.Where(m.ID.Eq(row.ID)).Delete()
	must(err)
	must(Migrate(db))
	n, err := m.Count()
	must(err)
	if n != 0 {
		t.Fatal("重启重新导入了已移出的错题")
	}
}
