package memory

import (
	"gorm.io/gorm"

	"kancil/server/modules/memory/model"
)

// Migrate runs GORM auto-migration for memory tables in master.db.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.MemoryBank{},
		&model.MemoryItem{},
		&model.MemoryMentalModel{},
		&model.MemoryDirective{},
	)
}
