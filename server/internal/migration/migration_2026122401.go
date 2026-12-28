package migration

import "gorm.io/gorm"

func init() {
	register(2026122401, "example", func(d *gorm.DB) error {
		// Do something
		return nil
	})
}
