package chat

import (
	"gorm.io/gorm"

	"kancil/server/modules/chat/model"
)

// Migrate runs GORM auto-migration for chat_sessions, chat_messages, and chat_artifacts in master.db.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.ChatSession{},
		&model.ChatMessage{},
		&model.ChatArtifact{},
	); err != nil {
		return err
	}

	// Backfill project_id from legacy project_path if present and drop old columns.
	if db.Migrator().HasTable("projects") && db.Migrator().HasColumn(&model.ChatSession{}, "project_path") {
		_ = db.Exec(`
			UPDATE chat_sessions
			SET project_id = (SELECT id FROM projects WHERE projects.path = chat_sessions.project_path)
			WHERE project_path != '' AND (project_id IS NULL OR project_id = '')
		`).Error
		_ = db.Exec(`UPDATE chat_sessions SET project_id = NULL WHERE project_id = ''`).Error
		_ = db.Migrator().DropColumn(&model.ChatSession{}, "project_path")
	}
	if db.Migrator().HasTable("projects") && db.Migrator().HasColumn(&model.ChatArtifact{}, "project_path") {
		_ = db.Exec(`
			UPDATE chat_artifacts
			SET project_id = (SELECT id FROM projects WHERE projects.path = chat_artifacts.project_path)
			WHERE project_path != '' AND (project_id IS NULL OR project_id = '')
		`).Error
		_ = db.Exec(`UPDATE chat_artifacts SET project_id = NULL WHERE project_id = ''`).Error
		_ = db.Migrator().DropColumn(&model.ChatArtifact{}, "project_path")
	}
	return nil
}
