package chat

import (
	"gorm.io/gorm"

	"kancil/server/modules/chat/model"
)

// Migrate runs GORM auto-migration for chat_sessions, chat_messages, and chat_artifacts in master.db.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.ChatSession{},
		&model.ChatMessage{},
		&model.ChatArtifact{},
	)
}
