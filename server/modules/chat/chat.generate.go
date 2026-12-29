package chat

import (
	"gorm.io/gorm"

	"kancil/server/modules/chat/model"
)

// Migrate runs GORM auto-migration for chat_sessions and chat_messages in master.db.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.ChatSession{},
		&model.ChatMessage{},
	)
}
