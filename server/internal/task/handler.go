package task

import (
	"learnify/server/internal/pkg/constant"

	"gorm.io/gorm"
)

type Handler struct {
	Examples                    [][]string
	Kind, SheetName, Mode, Help string
	Permission                  constant.PermissionDefinition
	Version, Limit              int
	Headers                     []string
	Save                        func(*gorm.DB, string, string, Row) error
}

var handlers = map[string]Handler{Questions.Kind: Questions}
