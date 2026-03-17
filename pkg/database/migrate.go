package database

import (
	"fmt"

	"gorm.io/gorm"
)

// AutoMigrate runs GORM's auto-migration for the provided model structs.
// It creates tables, missing columns, and missing indexes. It does NOT
// delete unused columns or change existing column types.
func AutoMigrate(db *gorm.DB, models ...any) error {
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("auto-migrating models: %w", err)
	}
	return nil
}
