package task

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
)

func processRows(db *gorm.DB, t *model.ImportTask, h Handler, rows []Row) error {
	if t.CommitMode == "atomic" {
		return processAtomic(db, t, h, rows)
	}
	if t.CommitMode != "per_item" {
		return invalid("未知提交策略")
	}
	apply := func(conn *gorm.DB, i int, r Row) error {
		return conn.Transaction(func(tx *gorm.DB) error {
			queries := repositories.Use(tx)
			task, item := queries.ImportTask, queries.ImportTaskItem
			owned := task.Where(
				task.ID.Eq(t.ID),
				task.AttemptCount.Eq(t.AttemptCount),
				task.Status.Eq("running"),
			)
			if _, e := task.Where(task.ID.Eq(t.ID), task.AttemptCount.Eq(t.AttemptCount), task.Status.Eq("running")).Clauses(clause.Locking{Strength: "UPDATE"}).First(); e != nil {
				return e
			}
			count, e := item.Where(item.TaskID.Eq(t.ID), item.ItemNo.Eq(i+1)).Count()
			if e != nil || count > 0 {
				return e
			}
			record := model.ImportTaskItem{
				TaskID:    t.ID,
				ItemNo:    i + 1,
				SourceRow: r.Number,
				Status:    "succeeded",
			}
			e = tx.Transaction(
				func(write *gorm.DB) error { return h.Save(write, t.CreatedBy, t.Options, r) },
			)
			counter := task.SuccessCount.Add(1)
			if e != nil {
				var business *httpx.CodeError
				if !errors.As(e, &business) {
					return e
				}
				record.Status = "failed"
				record.ErrorMessage = business.Message
				counter = task.FailureCount.Add(1)
			}
			if e = item.Create(&record); e != nil {
				return e
			}
			_, e = owned.UpdateSimple(counter, task.NextRunAt.Value(time.Now().Add(time.Minute)))
			return e
		})
	}
	for i, row := range rows {
		if e := apply(db, i, row); e != nil {
			return e
		}
	}
	return nil
}

// Keep the outer task lock while rolling back business writes on a row error.
func processAtomic(db *gorm.DB, t *model.ImportTask, h Handler, rows []Row) error {
	return db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		owned := q.ImportTask.Where(
			q.ImportTask.ID.Eq(t.ID),
			q.ImportTask.AttemptCount.Eq(t.AttemptCount),
			q.ImportTask.Status.Eq("running"),
		)
		current, e := q.ImportTask.Where(q.ImportTask.ID.Eq(t.ID), q.ImportTask.AttemptCount.Eq(t.AttemptCount), q.ImportTask.Status.Eq("running")).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First()
		if e != nil {
			return e
		}
		if current.SuccessCount+current.FailureCount > 0 {
			return nil
		}
		records := make([]*model.ImportTaskItem, 0, len(rows))
		failures := 0
		rollback := errors.New("atomic batch rejected")
		e = tx.Transaction(func(batch *gorm.DB) error {
			for i, row := range rows {
				item := &model.ImportTaskItem{
					TaskID:    t.ID,
					SourceRow: row.Number,
					ItemNo:    i + 1,
					Status:    "succeeded",
				}
				e := batch.Transaction(
					func(write *gorm.DB) error { return h.Save(write, t.CreatedBy, t.Options, row) },
				)
				if e != nil {
					var business *httpx.CodeError
					if !errors.As(e, &business) {
						return e
					}
					failures++
					item.Status = "failed"
					item.ErrorMessage = business.Message
				}
				records = append(records, item)
			}
			if failures > 0 {
				return rollback
			}
			return nil
		})
		if e != nil && !errors.Is(e, rollback) {
			return e
		}
		success := len(rows)
		if failures > 0 {
			success = 0
			for _, r := range records {
				if r.Status == "succeeded" {
					r.Status = "skipped"
				}
			}
		}
		if e = q.ImportTaskItem.CreateInBatches(records, 100); e != nil {
			return e
		}
		_, e = owned.UpdateSimple(
			q.ImportTask.SuccessCount.Value(success),
			q.ImportTask.FailureCount.Value(failures),
		)
		return e
	})
}
