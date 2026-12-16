// Package tenant carries a request's immutable organization identity.
package tenant

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type contextKey struct{}

var ErrScope = errors.New("missing or invalid organization scope")

func WithOrganization(ctx context.Context, id uint64) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}
func OrganizationID(ctx context.Context) uint64 {
	id, _ := ctx.Value(contextKey{}).(uint64)
	return id
}

// DB clones the connection; it never changes the process-wide DB or a service singleton.
func DB(db *gorm.DB, ctx context.Context) *gorm.DB {
	scoped := db.WithContext(ctx)
	if OrganizationID(ctx) == 0 {
		_ = scoped.AddError(ErrScope)
	}
	return scoped
}
func ID(db *gorm.DB) uint64 { return OrganizationID(db.Statement.Context) }
