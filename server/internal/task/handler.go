package task

import "gorm.io/gorm"

type Handler struct {
	Examples                                [][]string
	Kind, SheetName, Mode, Permission, Help string
	Version, Limit                          int
	Headers                                 []string
	Save                                    func(*gorm.DB, string, string, Row) error
}

var handlers = map[string]Handler{Questions.Kind: Questions}
