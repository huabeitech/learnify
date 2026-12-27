package training

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
)

var TrainingService = &trainingService{}

type trainingService struct{}

// Scope holds the caller identity and database session for a training operation.
type Scope struct {
	Q          *repositories.Query
	DB         *gorm.DB
	User       string
	ExamWindow string
}

func NewScope(db *gorm.DB, user string) *Scope {
	return &Scope{Q: repositories.Use(db), DB: db, User: user}
}
func (s *Scope) Tx(fn func(*Scope) error) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		child := NewScope(tx, s.User)
		child.ExamWindow = s.ExamWindow
		return fn(child)
	})
}
func invalid(msg string) error  { return httpx.NewError(httpx.CodeInvalidParam, msg) }
func conflict(msg string) error { return httpx.NewError(httpx.CodeConflict, msg) }

var lock = clause.Locking{Strength: "UPDATE"}

// Serialize tenant tree writes so parent validation stays valid until commit.
func (s *Scope) lockOrganizationTreeWrites() error {
	q := s.Q.Organization
	_, err := q.Clauses(lock).Where(q.ID.Eq(tenant.ID(s.DB))).First()
	return err
}

func text(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
func ptr[T any](v T) *T { return &v }

func missing(e error) bool { return errors.Is(e, gorm.ErrRecordNotFound) }
