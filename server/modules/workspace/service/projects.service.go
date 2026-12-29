package service

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"kancil/server/modules/workspace/model"
)

func newUUIDv7String() (string, error) {
	u, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString(), nil
	}
	return u.String(), nil
}

// ListProjects returns all registered projects ordered by newest first.
func (s *Service) ListProjects(ctx context.Context) ([]model.Project, error) {
	if s.db == nil {
		return []model.Project{}, nil
	}
	var rows []model.Project
	if err := s.db.WithContext(ctx).
		Order("created_at asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// GetProjectByID returns a registered project by its UUIDv7 ID.
func (s *Service) GetProjectByID(ctx context.Context, id string) (model.Project, error) {
	if s.db == nil {
		return model.Project{}, errors.New("database is not initialized")
	}
	var row model.Project
	if err := s.db.WithContext(ctx).Where("id = ?", strings.TrimSpace(id)).First(&row).Error; err != nil {
		return model.Project{}, err
	}
	return row, nil
}

// RegisterProject finds or creates a project record by normalized folder path with a UUIDv7 ID.
func (s *Service) RegisterProject(ctx context.Context, req model.RegisterProjectRequest) (model.Project, error) {
	if s.db == nil {
		return model.Project{}, errors.New("database is not initialized")
	}
	cleanPath := filepath.Clean(strings.TrimSpace(req.Path))
	if cleanPath == "" || cleanPath == "." {
		return model.Project{}, errors.New("project path is required")
	}

	var existing model.Project
	err := s.db.WithContext(ctx).Where("path = ?", cleanPath).First(&existing).Error
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Project{}, err
	}

	id, idErr := newUUIDv7String()
	if idErr != nil {
		return model.Project{}, idErr
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = filepath.Base(cleanPath)
		if name == "" || name == "." || name == string(filepath.Separator) {
			name = cleanPath
		}
	}

	proj := model.Project{
		ID:   id,
		Path: cleanPath,
		Name: name,
	}
	if err := s.db.WithContext(ctx).Create(&proj).Error; err != nil {
		return model.Project{}, err
	}
	return proj, nil
}

// DeleteProject removes a registered project by ID.
func (s *Service) DeleteProject(ctx context.Context, id string) error {
	if s.db == nil {
		return nil
	}
	return s.db.WithContext(ctx).Delete(&model.Project{}, "id = ?", strings.TrimSpace(id)).Error
}
