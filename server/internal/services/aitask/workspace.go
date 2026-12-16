package aitask

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
)

const uploadTimeout = 2 * time.Minute

func Space(tx *gorm.DB, task uint64) (*model.AIWorkspace, error) {
	if tenant.ID(tx) == 0 {
		return nil, tenant.ErrScope
	}
	w := repositories.Use(tx).AIWorkspace
	row, err := w.Clauses(lock).Where(w.TaskID.Eq(task)).First()
	if err != nil {
		return nil, err
	}
	if (row.Status != "active" && row.Status != "retained") || !row.CleanupAt.After(time.Now()) {
		return nil, ErrClosed
	}
	return row, nil
}

func Retain(tx *gorm.DB, task uint64, until time.Time) error {
	s, e := Space(tx, task)
	if e != nil {
		return e
	}
	q := repositories.Use(tx)
	a := q.AITask
	if _, e = a.Where(a.ID.Eq(task)).UpdateSimple(a.Deadline.Value(until)); e != nil {
		return e
	}
	w := q.AIWorkspace
	_, e = w.Where(w.ID.Eq(s.ID)).UpdateSimple(w.ExpiresAt.Value(until), w.CleanupAt.Value(until))
	return e
}

// Release is idempotent and only schedules disposal. Caller holds the task lock.
func Release(tx *gorm.DB, task uint64) error {
	if tenant.ID(tx) == 0 {
		return tenant.ErrScope
	}
	w := repositories.Use(tx).AIWorkspace
	_, e := w.Where(w.TaskID.Eq(task), w.Status.Eq("retained"), w.CleanupAt.Gt(time.Now())).
		UpdateSimple(w.CleanupAt.Value(time.Now()))
	return e
}

func (r *Runtime) Load(namespace, key string, dst any) (int, error) {
	var revision int
	err := r.Write(func(tx *gorm.DB) error {
		s, e := Space(tx, r.Task.ID)
		if e != nil {
			return e
		}
		q := repositories.Use(tx).AIWorkspaceState
		st, e := q.Where(q.WorkspaceID.Eq(s.ID), q.Namespace.Eq(namespace), q.Key.Eq(key)).First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil
		}
		if e != nil {
			return e
		}
		revision = st.Revision
		return json.Unmarshal([]byte(st.Value), dst)
	})
	return revision, err
}

// Save is a compare-and-swap checkpoint in a fenced tool transaction.
func (r *Runtime) Save(tx *gorm.DB, namespace, key string, revision int, value any) error {
	data, e := json.Marshal(value)
	if e != nil {
		return e
	}
	if len(data) > agentapi.MaxCheckpoint || len(namespace)+len(key) > 256 || namespace == "" ||
		key == "" {
		return ErrLimit
	}
	s, e := Space(tx, r.Task.ID)
	if e != nil {
		return e
	}
	q := repositories.Use(tx).AIWorkspaceState
	// The workspace lock serializes aggregate accounting and compare-and-swap.
	others, err := q.Select(q.Namespace, q.Key, q.Value).
		Where(q.WorkspaceID.Eq(s.ID)).
		Limit(65).
		Find()
	if err != nil {
		return err
	}
	total := len(data)
	entries := 1
	for _, other := range others {
		if other.Namespace == namespace && other.Key == key {
			continue
		}
		total += len(other.Value)
		entries++
	}
	if total > 8<<20 || entries > 64 {
		return ErrLimit
	}
	row, e := q.Where(q.WorkspaceID.Eq(s.ID), q.Namespace.Eq(namespace), q.Key.Eq(key)).First()
	if errors.Is(e, gorm.ErrRecordNotFound) && revision == 0 {
		return q.Create(
			&model.AIWorkspaceState{
				WorkspaceID: s.ID,
				Namespace:   namespace,
				Key:         key,
				Revision:    1,
				Value:       string(data),
			},
		)
	}
	if e != nil {
		return e
	}
	if revision != row.Revision {
		return ErrConflict
	}
	_, e = q.Where(q.ID.Eq(row.ID)).
		UpdateSimple(q.Revision.Value(revision+1), q.Value.Value(string(data)))
	return e
}

func reserve(
	db *gorm.DB,
	purpose storage.Purpose,
	name string,
	b []byte,
) (*model.AIWorkspaceFile, error) {
	limit := agentapi.MaxAsset
	if purpose == storage.AgentWorkspace && path.Ext(name) == ".pdf" {
		limit = agentapi.MaxPreview
	}
	if len(b) == 0 || len(b) > limit || tenant.ID(db) == 0 {
		return nil, ErrLimit
	}
	loc, err := storage.Reserve(
		storage.UploadOptions{
			Purpose:        purpose,
			OrganizationID: tenant.ID(db),
			Extension:      strings.TrimPrefix(path.Ext(name), "."),
		},
	)
	if err != nil {
		return nil, err
	}
	return &model.AIWorkspaceFile{
		Path:      uuid.NewString(),
		Operation: uuid.NewString(),
		Ownership: "owned",
		Status:    "pending",
		Provider:  loc.Provider,
		ObjectKey: loc.ObjectKey,
		Size:      int64(len(b)),
		Digest:    fmt.Sprintf("%x", sha256.Sum256(b)),
		Origin:    "{}",
	}, nil
}

func location(f *model.AIWorkspaceFile) storage.Location {
	return storage.Location{Provider: f.Provider, ObjectKey: f.ObjectKey}
}

func upload(ctx context.Context, f *model.AIWorkspaceFile, b []byte, recovering bool) error {
	ctx, cancel := context.WithTimeout(ctx, uploadTimeout)
	defer cancel()
	loc := location(f)
	if recovering {
		src, e := loc.Open(ctx)
		if e == nil {
			defer src.Close()
			h := sha256.New()
			n, e := io.Copy(h, io.LimitReader(src, f.Size+1))
			if e != nil {
				return e
			}
			if n != f.Size || fmt.Sprintf("%x", h.Sum(nil)) != f.Digest {
				return ErrConflict
			}
			return nil
		}
		if !errors.Is(e, fs.ErrNotExist) {
			return e
		}
	}
	return loc.WriteStream(ctx, bytes.NewReader(b), f.Size)
}

// StageInput commits the reservation before uploading. Unbound inputs are
// swept even if the submitting process exits or the business transaction fails.
func StageInput(
	db *gorm.DB,
	purpose storage.Purpose,
	name string,
	b []byte,
) (*model.AIWorkspaceFile, error) {
	f, e := reserve(db, purpose, name, b)
	if e != nil {
		return nil, e
	}
	f.Purpose = "input"
	if e = repositories.Use(db).AIWorkspaceFile.Create(f); e != nil {
		return nil, e
	}
	return f, upload(db.Statement.Context, f, b, false)
}

// DiscardInputs only claims unbound, successfully staged files. AcceptInput
// removes its reservation inside the business transaction. An in-flight or
// interrupted upload is left to the delayed sweeper.
func DiscardInputs(db *gorm.DB, files []*model.AIWorkspaceFile) {
	if len(files) == 0 || tenant.ID(db) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(db.Statement.Context), 10*time.Second)
	defer cancel()
	db = db.WithContext(ctx)
	q := repositories.Use(db).AIWorkspaceFile
	for _, f := range files {
		if ctx.Err() != nil {
			return
		}
		info, e := q.Where(q.ID.Eq(f.ID), q.WorkspaceID.Eq(0), q.Status.Eq("pending"), q.Operation.Eq(f.Operation)).
			UpdateSimple(q.Status.Value("deleting"))
		if e == nil && info.RowsAffected == 1 {
			_ = dispose(ctx, db, f)
		}
	}
}

func attach(tx *gorm.DB, user, name string, f *model.AIWorkspaceFile, data []byte) (uint64, error) {
	a := model.Attachment{
		Name:        name,
		Size:        f.Size,
		ContentType: http.DetectContentType(data),
		StorageType: f.Provider,
		ObjectKey:   f.ObjectKey,
		CreatedBy:   user,
		UpdatedBy:   user,
	}
	err := repositories.Use(tx).Attachment.Create(&a)
	return a.ID, err
}

func AcceptInput(tx *gorm.DB, user, name string, data []byte, id uint64) (uint64, error) {
	q := repositories.Use(tx).AIWorkspaceFile
	f, e := q.Clauses(lock).Where(q.ID.Eq(id), q.WorkspaceID.Eq(0), q.Status.Eq("pending")).First()
	if e != nil {
		return 0, e
	}
	if f.Digest != fmt.Sprintf("%x", sha256.Sum256(data)) {
		return 0, ErrConflict
	}
	aid, e := attach(tx, user, name, f, data)
	if e != nil {
		return 0, e
	}
	_, e = q.Where(q.ID.Eq(f.ID)).Delete()
	return aid, e
}

func Reference(tx *gorm.DB, space, attachment uint64, name string) error {
	if !validPath(name) || space == 0 {
		return ErrConflict
	}
	q := repositories.Use(tx)
	a := q.Attachment
	file, e := a.Where(a.ID.Eq(attachment)).First()
	if e != nil {
		return e
	}
	return q.AIWorkspaceFile.Create(
		&model.AIWorkspaceFile{
			WorkspaceID:  space,
			AttachmentID: attachment,
			Path:         name,
			Ownership:    "referenced",
			Status:       "ready",
			Purpose:      "input",
			Origin:       "{}",
			Size:         file.Size,
			Provider:     file.StorageType,
			ObjectKey:    file.ObjectKey,
		},
	)
}

func validPath(name string) bool {
	return fs.ValidPath(name) && name != "." && len(name) <= 255 &&
		!strings.ContainsAny(name, "\\:\x00")
}

func (r *Runtime) Open(ctx context.Context, name string) (io.ReadCloser, int64, error) {
	if !validPath(name) {
		return nil, 0, ErrConflict
	}
	var file *model.AIWorkspaceFile
	e := r.Write(func(tx *gorm.DB) error {
		s, e := Space(tx, r.Task.ID)
		if e != nil {
			return e
		}
		q := repositories.Use(tx).AIWorkspaceFile
		file, e = q.Where(q.WorkspaceID.Eq(s.ID), q.Path.Eq(name), q.Status.Eq("ready")).First()
		return e
	})
	if e != nil {
		return nil, 0, e
	}
	src, e := location(file).Open(ctx)
	return src, file.Size, e
}

// Put is idempotent by virtual path and digest. Operation is the opaque asset
// reference, never a physical key, and survives a retry after an ambiguous PUT.
func (r *Runtime) Put(
	ctx context.Context,
	name, purpose string,
	b []byte,
	origin any,
) (string, error) {
	if !validPath(name) || (purpose != "asset" && purpose != "temporary" && purpose != "output") {
		return "", ErrConflict
	}
	f, e := reserve(r.db, storage.AgentWorkspace, name, b)
	if e != nil {
		return "", e
	}
	encoded, e := json.Marshal(origin)
	if e != nil {
		return "", e
	}
	if len(encoded) > 4096 {
		return "", ErrLimit
	}
	f.Path = name
	f.Purpose = purpose
	f.Origin = string(encoded)
	recovering := false
	e = r.Write(func(tx *gorm.DB) error {
		s, e := Space(tx, r.Task.ID)
		if e != nil {
			return e
		}
		q := repositories.Use(tx)
		a := q.AIWorkspaceFile
		old, e := a.Where(a.WorkspaceID.Eq(s.ID), a.Path.Eq(name)).First()
		if e == nil {
			if old.Digest != f.Digest || old.Purpose != purpose || old.Ownership != "owned" ||
				old.Status == "deleting" {
				return ErrConflict
			}
			f = old
			recovering = true
			return nil
		}
		if !errors.Is(e, gorm.ErrRecordNotFound) {
			return e
		}
		if s.Status != "active" || s.Used+s.Reserved+f.Size > s.Quota {
			return ErrLimit
		}
		f.WorkspaceID = s.ID
		if e = a.Create(f); e != nil {
			return e
		}
		w := q.AIWorkspace
		_, e = w.Where(w.ID.Eq(s.ID)).UpdateSimple(w.Reserved.Value(s.Reserved + f.Size))
		return e
	})
	if e != nil || f.Status == "ready" {
		if e != nil {
			return "", e
		}
		return f.Operation, nil
	}
	if e = upload(ctx, f, b, recovering); e != nil {
		return "", e
	}
	e = r.Write(func(tx *gorm.DB) error {
		s, e := Space(tx, r.Task.ID)
		if e != nil {
			return e
		}
		q := repositories.Use(tx)
		a := q.AIWorkspaceFile
		row, e := a.Clauses(lock).Where(a.ID.Eq(f.ID), a.WorkspaceID.Eq(s.ID)).First()
		if e != nil {
			return e
		}
		if row.Status == "ready" {
			return nil
		}
		if row.Status != "pending" || s.Status != "active" {
			return ErrClosed
		}
		id, e := attach(tx, r.Task.CreatedBy, path.Base(name), f, b)
		if e != nil {
			return e
		}
		if _, e = a.Where(a.ID.Eq(f.ID)).UpdateSimple(a.AttachmentID.Value(id), a.Status.Value("ready")); e != nil {
			return e
		}
		w := q.AIWorkspace
		if _, e = w.Where(w.ID.Eq(s.ID)).UpdateSimple(w.Reserved.Value(s.Reserved-f.Size), w.Used.Value(s.Used+f.Size)); e != nil {
			return e
		}
		return event(tx, &r.Task, "file", f.Operation)
	})
	return f.Operation, e
}

// ValidateAssets checks the distinct image references submitted with a draft.
func ValidateAssets(tx *gorm.DB, task uint64, refs []string) error {
	if len(refs) == 0 {
		return nil
	}
	s, e := Space(tx, task)
	if e != nil {
		return e
	}
	f := repositories.Use(tx).AIWorkspaceFile
	n, e := f.Where(f.WorkspaceID.Eq(s.ID), f.Status.Eq("ready"), f.Purpose.Eq("asset"), f.Ownership.Eq("owned"), f.Operation.In(refs...)).
		Count()
	if e != nil {
		return e
	}
	if n != int64(len(refs)) {
		return ErrConflict
	}
	return nil
}

// Adopt transfers only explicitly referenced, fully confirmed assets. Call
// inside the transaction that persists the permanent ownership records.
func Adopt(tx *gorm.DB, task uint64, refs []string) (map[string]uint64, error) {
	s, e := Space(tx, task)
	if e != nil {
		return nil, e
	}
	out := map[string]uint64{}
	if len(refs) == 0 {
		return out, nil
	}
	q := repositories.Use(tx).AIWorkspaceFile
	files, e := q.Clauses(lock).
		Where(q.WorkspaceID.Eq(s.ID), q.Status.Eq("ready"), q.Purpose.Eq("asset"), q.Ownership.Eq("owned"), q.Operation.In(refs...)).
		Order(q.ID).
		Find()
	if e != nil {
		return nil, e
	}
	for _, f := range files {
		if _, e = q.Where(q.ID.Eq(f.ID)).UpdateSimple(q.Ownership.Value("adopted")); e != nil {
			return nil, e
		}
		out[f.Operation] = f.AttachmentID
	}
	for _, ref := range refs {
		if out[ref] == 0 {
			return nil, ErrConflict
		}
	}
	return out, nil
}
