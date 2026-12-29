package workspace

import (
	"gorm.io/gorm"

	"kancil/server/modules/workspace/model"
)

// Migrate runs GORM auto-migration for workspace tables in master.db.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&model.Project{}, &model.WorkspaceTab{}); err != nil {
		return err
	}

	// Backfill project_id from legacy project_path and drop old column.
	if db.Migrator().HasColumn(&model.WorkspaceTab{}, "project_path") {
		_ = db.Exec(`
			UPDATE workspace_tabs
			SET project_id = (SELECT id FROM projects WHERE projects.path = workspace_tabs.project_path)
			WHERE project_path != '' AND (project_id IS NULL OR project_id = '')
		`).Error
		_ = db.Exec(`UPDATE workspace_tabs SET project_id = NULL WHERE project_id = ''`).Error
		_ = db.Migrator().DropColumn(&model.WorkspaceTab{}, "project_path")
	}

	// Remove any stale chat tabs whose session belongs to a different project_id.
	if db.Migrator().HasTable("chat_sessions") {
		_ = db.Exec(`
			DELETE FROM workspace_tabs
			WHERE kind = 'chat' AND session_id != ''
			  AND EXISTS (
				SELECT 1 FROM chat_sessions s
				WHERE s.id = workspace_tabs.session_id
				  AND COALESCE(s.project_id, '') != COALESCE(workspace_tabs.project_id, '')
			  )
		`).Error
	}
	return nil
}
