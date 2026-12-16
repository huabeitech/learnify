package tenant

import (
	"fmt"
	"reflect"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Register applies the same isolation to GORM Gen queries, transactions and
// ORM queries. Raw SQL must bind its organization predicate explicitly.
// Unscoped connections are reserved for authentication, bootstrap and workers
// which enumerate organizations; browser handlers always use DB(ctx).
func Register(db *gorm.DB) {
	if db.Callback().Query().Get("tenant:query") != nil {
		return
	}
	registrations := []error{
		db.Callback().Query().Before("gorm:query").Register("tenant:query", scope),
		db.Callback().Row().Before("gorm:row").Register("tenant:row", scope),
		db.Callback().
			Update().
			Before("gorm:update").
			Register("tenant:update", func(tx *gorm.DB) { scope(tx); validateUpdates(tx) }),
		db.Callback().Delete().Before("gorm:delete").Register("tenant:delete", scope),
		db.Callback().Create().Before("gorm:before_create").Register("tenant:create", assign),
	}
	for _, err := range registrations {
		if err != nil {
			panic(fmt.Errorf("register tenant isolation: %w", err))
		}
	}
}

func scope(db *gorm.DB) {
	id := ID(db)
	if id == 0 || db.Statement.Schema == nil {
		return
	}
	if f := db.Statement.Schema.LookUpField("OrganizationID"); f != nil {
		db.Statement.AddClause(
			clause.Where{
				Exprs: []clause.Expression{
					clause.Eq{
						Column: clause.Column{Table: db.Statement.Table, Name: f.DBName},
						Value:  id,
					},
				},
			},
		)
	}
}

// Parent names are deliberately explicit: arbitrary ID fields are not trusted
// as tenant sources. Schema-driven validation lives here because GORM Gen cannot
// express a constraint over a runtime-selected model/field.
var parents = map[string]string{
	"UserID": "user", "RoleID": "role",
}

func assign(db *gorm.DB) {
	if db.Statement.Schema == nil {
		return
	}
	org := db.Statement.Schema.LookUpField("OrganizationID")
	if org == nil {
		return
	}
	each(db.Statement.ReflectValue, func(v reflect.Value) {
		current, _ := org.ValueOf(db.Statement.Context, v)
		id, _ := current.(uint64)
		if pointer, ok := current.(*uint64); ok && pointer != nil {
			id = *pointer
		}
		scopeID := ID(db)
		if scopeID == 0 && id == 0 {
			return
		}
		if scopeID != 0 {
			if id != 0 && id != scopeID {
				_ = db.AddError(ErrScope)
				return
			}
			id = scopeID
		}
		// Save/upsert must not overwrite another tenant's row through its global PK.
		if scopeID != 0 {
			if pk := db.Statement.Schema.PrioritizedPrimaryField; pk != nil {
				value, zero := pk.ValueOf(db.Statement.Context, v)
				if !zero {
					if key := value; key != nil {
						existing, found, err := parentOrganization(db, db.Statement.Table, key)
						if err != nil {
							_ = db.AddError(err)
							return
						}
						if found && existing != id {
							_ = db.AddError(ErrScope)
							return
						}
					}
				}
			}
		}
		for name, table := range parents {
			f := db.Statement.Schema.LookUpField(name)
			if f == nil {
				continue
			}
			value, zero := f.ValueOf(db.Statement.Context, v)
			if zero {
				continue
			}
			rv := reflect.ValueOf(value)
			if rv.Kind() == reflect.Pointer {
				if rv.IsNil() {
					continue
				}
				rv = rv.Elem()
			}
			if (rv.Kind() != reflect.Uint64 && rv.Kind() != reflect.String) || rv.IsZero() {
				continue
			}
			parentID, found, err := parentOrganization(db, table, rv.Interface())
			if err != nil {
				_ = db.AddError(err)
				return
			}
			// A scoped request can only reference parents from its own organization.
			if !found || parentID == 0 {
				if scopeID != 0 || id != 0 {
					_ = db.AddError(fmt.Errorf("%w: invalid %s", ErrScope, name))
					return
				}
				continue
			}
			if id == 0 {
				id = parentID
			}
			if id != parentID {
				_ = db.AddError(fmt.Errorf("%w: cross-organization %s", ErrScope, name))
				return
			}
		}
		if err := org.Set(db.Statement.Context, v, id); err != nil {
			_ = db.AddError(err)
		}
	})
}
func each(v reflect.Value, fn func(reflect.Value)) {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		for i := 0; i < v.Len(); i++ {
			each(v.Index(i), fn)
		}
		return
	}
	if v.Kind() == reflect.Struct {
		fn(v)
	}
}
func parentOrganization(db *gorm.DB, table string, id any) (uint64, bool, error) {
	var row struct{ OrganizationID uint64 }
	// Dynamic metadata lookup is infrastructure, not a business query; all table
	// names come from model schemas or the fixed allowlist; values are bound.
	result := db.Session(&gorm.Session{NewDB: true}).
		Table(table).
		Select("organization_id").
		Where(clause.Eq{Column: clause.Column{Name: "id"}, Value: id}).
		Limit(1).
		Scan(&row)
	return row.OrganizationID, result.RowsAffected > 0, result.Error
}
func validateUpdates(db *gorm.DB) {
	if ID(db) == 0 || db.Statement.Schema == nil ||
		db.Statement.Schema.LookUpField("OrganizationID") == nil {
		return
	}
	values := map[string]interface{}{}
	if dest, ok := db.Statement.Dest.(map[string]interface{}); ok {
		for k, v := range dest {
			values[k] = v
		}
	}
	if set, ok := db.Statement.Clauses["SET"].Expression.(clause.Set); ok {
		for _, assignment := range set {
			values[assignment.Column.Name] = assignment.Value
		}
	}
	for key, value := range values {
		f := db.Statement.Schema.LookUpField(key)
		if f == nil {
			continue
		}
		if f.Name == "OrganizationID" {
			_ = db.AddError(ErrScope)
			return
		}
		table, ok := parents[f.Name]
		if !ok {
			continue
		}
		// Gen Value assignments are SQL expressions; recover their bound literal.
		if expr, ok := value.(clause.Expr); ok && len(expr.Vars) == 1 {
			value = expr.Vars[0]
		}
		rv := reflect.ValueOf(value)
		if !rv.IsValid() {
			continue
		}
		if rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				continue
			}
			rv = rv.Elem()
		}
		if (rv.Kind() != reflect.Uint64 && rv.Kind() != reflect.String) || rv.IsZero() {
			continue
		}
		id, found, err := parentOrganization(db, table, rv.Interface())
		if err != nil {
			_ = db.AddError(err)
			return
		}
		if !found || id != ID(db) {
			_ = db.AddError(ErrScope)
			return
		}
	}
}
