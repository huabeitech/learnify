package task

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/storage"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Submit(db *gorm.DB, h Handler, user, key, name, options string, data []byte) (uint64, error) {
	hash := fmt.Sprintf("%x", sha256.Sum256(append([]byte(h.Kind+"\x00"+options+"\x00"), data...)))
	t := model.ImportTask{
		Kind:           h.Kind,
		CreatedBy:      user,
		RequestKey:     key,
		RequestHash:    hash,
		SourceFileName: name,
		Options:        options,
		CommitMode:     h.Mode,
		SchemaVersion:  h.Version,
		Status:         "queued",
		NextRunAt:      time.Now(),
	}
	var file *model.Attachment
	e := db.Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "organization_id"}, {Name: "created_by"}, {Name: "request_key"}}, DoNothing: true}).
			Create(&t)
		if res.Error != nil {
			return res.Error
		}
		q := repositories.Use(tx)
		if res.RowsAffected == 0 {
			old, e := q.ImportTask.Where(q.ImportTask.CreatedBy.Eq(user), q.ImportTask.RequestKey.Eq(key)).
				First()
			if e != nil {
				return e
			}
			if old.RequestHash != hash {
				return httpx.NewError(httpx.CodeConflict, "提交标识已用于其他文件")
			}
			t.ID = old.ID
			return nil
		}
		var err error
		file, err = services.AttachmentService.Upload(
			tx.Statement.Context,
			q,
			storage.QuestionImport,
			name,
			data,
			user,
		)
		if err != nil {
			return err
		}
		_, err = q.ImportTask.Where(q.ImportTask.ID.Eq(t.ID)).
			UpdateSimple(q.ImportTask.SourceAttachmentID.Value(file.ID))
		return err
	})
	if e != nil && file != nil {
		location := storage.Location{Provider: file.StorageType, ObjectKey: file.ObjectKey}
		e = errors.Join(e, location.Delete(context.WithoutCancel(db.Statement.Context)))
	}
	return t.ID, e
}
func source(db *gorm.DB, t *model.ImportTask, h Handler) (Sheet, error) {
	q := repositories.Use(db).Attachment
	a, e := q.Where(q.ID.Eq(t.SourceAttachmentID)).First()
	if e != nil {
		return Sheet{}, e
	}
	location := storage.Location{Provider: a.StorageType, ObjectKey: a.ObjectKey}
	r, e := location.Open(db.Statement.Context)
	if e != nil {
		return Sheet{}, e
	}
	defer r.Close()
	b, e := io.ReadAll(r)
	if e != nil {
		return Sheet{}, e
	}
	return parse(b, h)
}

func ListImports(db *gorm.DB, h Handler, user string) ([]dto.ImportRecord, error) {
	q := repositories.Use(db).ImportTask
	rows, err := q.Where(q.Kind.Eq(h.Kind), q.CreatedBy.Eq(user)).Order(q.ID.Desc()).Find()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	records := make([]dto.ImportRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, dto.ImportRecord{
			ID: row.ID, Name: row.SourceFileName, Status: row.Status,
			Total: row.TotalCount, Success: row.SuccessCount, Failed: row.FailureCount,
			Error: row.ErrorMessage, CreatedAt: row.CreatedAt,
			Expired: row.ExpiresAt != nil && !row.ExpiresAt.After(now),
		})
	}
	return records, nil
}

func Report(db *gorm.DB, h Handler, user string, id uint64) ([]byte, error) {
	tasks := repositories.Use(db).ImportTask
	t, err := tasks.Where(tasks.ID.Eq(id), tasks.CreatedBy.Eq(user), tasks.Kind.Eq(h.Kind)).First()
	if err != nil {
		return nil, err
	}
	if t.ExpiresAt != nil && !t.ExpiresAt.After(time.Now()) {
		return nil, httpx.NewError(httpx.CodeNotFound, "失败文件已过期")
	}

	sheet, e := source(db, t, h)
	if e != nil {
		return nil, e
	}
	q := repositories.Use(db).ImportTaskItem
	items, e := q.Where(q.TaskID.Eq(t.ID), q.Status.Eq("failed")).Order(q.ItemNo).Find()
	if e != nil {
		return nil, e
	}
	if len(items) == 0 {
		return nil, invalid("没有失败数据")
	}
	var rows [][]string
	for _, item := range items {
		r := sheet.Rows[item.ItemNo-1]
		rows = append(rows, append(r.Values, strconv.Itoa(r.Number), item.ErrorMessage))
	}
	return Workbook(h, rows, true)
}
