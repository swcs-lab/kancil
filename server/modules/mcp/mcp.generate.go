package mcp

import (
	"gorm.io/gorm"

	"kancil/server/modules/mcp/model"
)

// Migrate runs GORM auto-migration for the mcp_servers table in master.db.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.MCPServer{})
}
