package repositories

import (
	"strings"

	"gorm.io/gen/field"
)

// SearchContains uses an explicit escape because LIKE defaults vary across databases.
func SearchContains(column field.Expr, keyword string) field.Expr {
	pattern := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(keyword)
	return field.NewUnsafeFieldRaw("? LIKE ? ESCAPE '!'", column.RawExpr(), "%"+pattern+"%")
}
