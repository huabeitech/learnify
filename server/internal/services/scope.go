package services

import (
	"errors"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// accountScope 仅绑定当前操作的数据库会话，事务内的权限校验与写入共用该会话。
type accountScope struct{ database *gorm.DB }

func (s *accountScope) db() *gorm.DB {
	if s.database != nil {
		return s.database
	}
	return sqls.DB()
}

func (s *accountScope) query() *repositories.Query { return repositories.Use(s.db()) }

// Scope holds the caller identity and database session for an organization operation.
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
func lockOrganizationTreeWrites(s *Scope) error {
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
