package service

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"kancil/server/modules/workspace/model"
)

func normalizeProjectIDPtr(p *string) *string {
	if p == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*p)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func scopeWhereClause(tx *gorm.DB, projectID *string) *gorm.DB {
	if projectID == nil || strings.TrimSpace(*projectID) == "" {
		return tx.Where("project_id IS NULL")
	}
	return tx.Where("project_id = ?", strings.TrimSpace(*projectID))
}

func sameScope(a, b *string) bool {
	var va, vb string
	if a != nil {
		va = strings.TrimSpace(*a)
	}
	if b != nil {
		vb = strings.TrimSpace(*b)
	}
	return va == vb
}

// ListTabs returns persisted header tabs for a project_id ("" for no-folder) ordered by sort_order.
// It also filters out and cleans up any chat tabs whose underlying session belongs to a different project_id.
func (s *Service) ListTabs(ctx context.Context, projectID string) ([]model.WorkspaceTab, error) {
	if s.db == nil {
		return []model.WorkspaceTab{}, nil
	}
	clean := strings.TrimSpace(projectID)
	var scopePtr *string
	if clean != "" {
		scopePtr = &clean
	}

	var rows []model.WorkspaceTab
	if err := scopeWhereClause(s.db.WithContext(ctx), scopePtr).
		Order("sort_order asc, created_at asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	var sessionIDs []string
	for _, r := range rows {
		if r.Kind == "chat" && strings.TrimSpace(r.SessionID) != "" {
			sessionIDs = append(sessionIDs, r.SessionID)
		}
	}
	if len(sessionIDs) == 0 {
		return rows, nil
	}

	type sessionScope struct {
		ID        string
		ProjectID *string
	}
	var sessions []sessionScope
	if err := s.db.WithContext(ctx).
		Table("chat_sessions").
		Select("id, project_id").
		Where("id IN ?", sessionIDs).
		Scan(&sessions).Error; err != nil {
		return rows, nil
	}

	sessionScopeMap := make(map[string]*string, len(sessions))
	for _, ss := range sessions {
		sessionScopeMap[ss.ID] = ss.ProjectID
	}

	filtered := make([]model.WorkspaceTab, 0, len(rows))
	var staleIDs []string
	for _, r := range rows {
		if r.Kind == "chat" && r.SessionID != "" {
			if actualProj, ok := sessionScopeMap[r.SessionID]; ok && !sameScope(actualProj, scopePtr) {
				staleIDs = append(staleIDs, r.ID)
				continue
			}
		}
		filtered = append(filtered, r)
	}
	if len(staleIDs) > 0 {
		_ = s.db.WithContext(ctx).Delete(&model.WorkspaceTab{}, "id IN ?", staleIDs).Error
	}
	return filtered, nil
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
	scopePtr := normalizeProjectIDPtr(req.ProjectID)
	tab := model.WorkspaceTab{
		ID:        id,
		ProjectID: scopePtr,
		Kind:      strings.TrimSpace(req.Kind),
		Title:     strings.TrimSpace(req.Title),
		FilePath:  strings.TrimSpace(req.FilePath),
		SessionID: strings.TrimSpace(req.SessionID),
		SortOrder: req.SortOrder,
		IsActive:  req.IsActive,
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.IsActive {
			if err := scopeWhereClause(tx.Model(&model.WorkspaceTab{}), scopePtr).
				Update("is_active", false).Error; err != nil {
				return err
			}
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"project_id", "kind", "title", "file_path", "session_id", "sort_order", "is_active", "updated_at"}),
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
	scopePtr := normalizeProjectIDPtr(req.ProjectID)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.ActiveTabID != "" {
			if err := scopeWhereClause(tx.Model(&model.WorkspaceTab{}), scopePtr).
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
					ID:        id,
					ProjectID: scopePtr,
					Kind:      strings.TrimSpace(item.Kind),
					Title:     strings.TrimSpace(item.Title),
					FilePath:  strings.TrimSpace(item.FilePath),
					SessionID: strings.TrimSpace(item.SessionID),
					SortOrder: idx,
					IsActive:  req.ActiveTabID != "" && id == req.ActiveTabID,
				}
				if err := tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "id"}},
					DoUpdates: clause.AssignmentColumns([]string{"project_id", "kind", "title", "file_path", "session_id", "sort_order", "is_active", "updated_at"}),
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
			if err := scopeWhereClause(tx.Model(&model.WorkspaceTab{}).Where("id = ?", id), scopePtr).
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
