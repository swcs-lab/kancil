package workspace

import (
	"gorm.io/gorm"

	"kancil/server/modules/workspace/model"
)

// Migrate runs GORM auto-migration for workspace tables in master.db.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Project{}, &model.WorkspaceTab{})
}
