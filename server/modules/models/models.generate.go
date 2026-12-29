package models

import (
	"gorm.io/gorm"

	"kancil/server/modules/models/model"
)

// Migrate runs GORM auto-migration for model_routers and model_router_entries in master.db.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.ModelRouter{}, &model.ModelRouterEntry{})
}
