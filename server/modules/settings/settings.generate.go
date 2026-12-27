package settings

import (
	"gorm.io/gorm"

	"kancil/server/modules/settings/model"
)

// Migrate runs GORM auto-migration for the settings table.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Setting{})
}
