package service

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"kancil/server/modules/workspace/model"
)

// ListTabs returns persisted header tabs for a project_path ("" for no-folder) ordered by sort_order.
func (s *Service) ListTabs(ctx context.Context, projectPath string) ([]model.WorkspaceTab, error) {
	if s.db == nil {
		return []model.WorkspaceTab{}, nil
	}
	clean := strings.TrimSpace(projectPath)
	var rows []model.WorkspaceTab
	if err := s.db.WithContext(ctx).
		Where("project_path = ?", clean).
		Order("sort_order asc, created_at asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// UpsertTab inserts or updates a persisted header tab and optionally marks it active within its scope.
func (s *Service) UpsertTab(ctx context.Context, req model.UpsertTabRequest) (model.WorkspaceTab, error) {
	if s.db == nil {
		return model.WorkspaceTab{}, errors.New("database is not initialized")
	}
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return model.WorkspaceTab{}, errors.New("tab id is required")
	}
	cleanScope := strings.TrimSpace(req.ProjectPath)
	tab := model.WorkspaceTab{
		ID:          id,
		ProjectPath: cleanScope,
		Kind:        strings.TrimSpace(req.Kind),
		Title:       strings.TrimSpace(req.Title),
		FilePath:    strings.TrimSpace(req.FilePath),
		SessionID:   strings.TrimSpace(req.SessionID),
		SortOrder:   req.SortOrder,
		IsActive:    req.IsActive,
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.IsActive {
			if err := tx.Model(&model.WorkspaceTab{}).
				Where("project_path = ?", cleanScope).
				Update("is_active", false).Error; err != nil {
				return err
			}
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"project_path", "kind", "title", "file_path", "session_id", "sort_order", "is_active", "updated_at"}),
		}).Create(&tab).Error
	})
	if err != nil {
		return model.WorkspaceTab{}, err
	}
	return tab, nil
}

// ReorderTabs persists drag-and-drop sort_order and active tab selection for a scope.
func (s *Service) ReorderTabs(ctx context.Context, req model.ReorderTabsRequest) error {
	if s.db == nil {
		return nil
	}
	cleanScope := strings.TrimSpace(req.ProjectPath)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.ActiveTabID != "" {
			if err := tx.Model(&model.WorkspaceTab{}).
				Where("project_path = ?", cleanScope).
				Update("is_active", false).Error; err != nil {
				return err
			}
		}
		if len(req.Tabs) > 0 {
			for idx, item := range req.Tabs {
				id := strings.TrimSpace(item.ID)
				if id == "" {
					continue
				}
				tab := model.WorkspaceTab{
					ID:          id,
					ProjectPath: cleanScope,
					Kind:        strings.TrimSpace(item.Kind),
					Title:       strings.TrimSpace(item.Title),
					FilePath:    strings.TrimSpace(item.FilePath),
					SessionID:   strings.TrimSpace(item.SessionID),
					SortOrder:   idx,
					IsActive:    req.ActiveTabID != "" && id == req.ActiveTabID,
				}
				if err := tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "id"}},
					DoUpdates: clause.AssignmentColumns([]string{"project_path", "kind", "title", "file_path", "session_id", "sort_order", "is_active", "updated_at"}),
				}).Create(&tab).Error; err != nil {
					return err
				}
			}
			return nil
		}
		for idx, id := range req.TabIDs {
			updates := map[string]any{"sort_order": idx}
			if req.ActiveTabID != "" {
				updates["is_active"] = (id == req.ActiveTabID)
			}
			if err := tx.Model(&model.WorkspaceTab{}).
				Where("id = ? AND project_path = ?", id, cleanScope).
				Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteTab removes a persisted header tab by ID.
func (s *Service) DeleteTab(ctx context.Context, id string) error {
	if s.db == nil {
		return nil
	}
	return s.db.WithContext(ctx).Delete(&model.WorkspaceTab{}, "id = ?", strings.TrimSpace(id)).Error
}
