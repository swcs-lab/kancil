package setup

import (
	"gorm.io/gorm"

	"kancil/server/modules/setup/model"
)

// Migrate runs GORM auto-migration for setup tables.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.AppSetting{},
		&model.AIProvider{},
		&model.AgentCustomization{},
	)
}
