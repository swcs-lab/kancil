package service

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"gorm.io/gorm"

	"kancil/server/core/agent"
	"kancil/server/core/embedding"
	"kancil/server/core/sysinfo"
	setupmodel "kancil/server/modules/setup/model"
)

// RecommendRequest carries optional unsaved Step 2 provider credentials and user preferences.
type RecommendRequest struct {
	ProviderType string `json:"provider_type"`
	APIKey       string `json:"api_key"`
	BaseURL      string `json:"base_url"`
	ModelName    string `json:"model_name"`
	UseCase      string `json:"use_case"`
	Language     string `json:"language"`
}

// DownloadRequest identifies the embedding model to download locally.
type DownloadRequest struct {
	ModelID string `json:"model_id"`
}

// CatalogResponse matches the frontend dropdown payload with device specs, AI recommendation, and enriched models.
type CatalogResponse struct {
	DeviceSpecs      sysinfo.DeviceSpecs       `json:"device_specs"`
	AIRecommendation embedding.AIRecommendation `json:"ai_recommendation"`
	Models           []embedding.EnrichedModel `json:"models"`
}

// Service manages embedding catalog inspection, hardware-aware recommendation, and local model downloads.
type Service struct {
	db       *gorm.DB
	embedder embedding.Embedder
	webFS    fs.FS
}

// New creates a new embedding Service.
func New(db *gorm.DB, embedder embedding.Embedder, webFS fs.FS) *Service {
	return &Service{
		db:       db,
		embedder: embedder,
		webFS:    webFS,
	}
}

// GetCatalog reads web/public/embedding-models.json via fs.FS, checks host specs, and gets an AI recommendation.
func (s *Service) GetCatalog(ctx context.Context, req RecommendRequest) (*CatalogResponse, error) {
	catalog, err := embedding.LoadCatalog(s.webFS)
	if err != nil {
		return nil, err
	}

	targetPath := ""
	if s.embedder != nil {
		targetPath = s.embedder.ModelPath()
	}
	specs := sysinfo.GetDeviceSpecs(targetPath)

	providerCfg := s.resolveProviderConfig(req)
	rec := embedding.RecommendModel(ctx, specs, catalog, providerCfg, req.UseCase, req.Language)

	enriched := make([]embedding.EnrichedModel, 0, len(catalog))
	for _, m := range catalog {
		downloaded := false
		if s.embedder != nil {
			downloaded = s.embedder.IsModelDownloaded(m.ID)
		}
		localizedNotes := m.ResolveNotes(req.Language)
		meta := m
		meta.Notes = localizedNotes
		enriched = append(enriched, embedding.EnrichedModel{
			ID:            m.ID,
			Label:         fmt.Sprintf("%s (%s)", m.ID, m.Size),
			Tooltip:       localizedNotes,
			Status:        embedding.EvaluateCompatibility(m, specs),
			IsRecommended: m.ID == rec.RecommendedModelID,
			IsDownloaded:  downloaded,
			Metadata:      meta,
		})
	}

	return &CatalogResponse{
		DeviceSpecs:      specs,
		AIRecommendation: rec,
		Models:           enriched,
	}, nil
}

// DownloadModel downloads and initializes the selected local embedding model into EMBEDDING_MODEL_PATH.
func (s *Service) DownloadModel(ctx context.Context, modelID string) error {
	if s.embedder == nil {
		return fmt.Errorf("embedding service is not initialized")
	}
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		modelID = embedding.DefaultModelID
	}

	catalog, err := embedding.LoadCatalog(s.webFS)
	if err == nil && len(catalog) > 0 {
		found := false
		for _, m := range catalog {
			if m.ID == modelID {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unknown embedding model %q", modelID)
		}
	}

	return s.embedder.DownloadAndInitModel(ctx, modelID)
}

func (s *Service) resolveProviderConfig(req RecommendRequest) agent.ProviderConfig {
	if strings.TrimSpace(req.ProviderType) != "" {
		return agent.ProviderConfig{
			ProviderType: req.ProviderType,
			APIKey:       req.APIKey,
			BaseURL:      req.BaseURL,
			ModelName:    req.ModelName,
		}
	}

	if s.db == nil {
		return agent.ProviderConfig{}
	}

	var active setupmodel.AIProvider
	if err := s.db.WithContext(context.Background()).Where("is_active = ?", true).First(&active).Error; err != nil {
		return agent.ProviderConfig{}
	}

	return agent.ProviderConfig{
		ProviderType: active.ProviderType,
		APIKey:       active.APIKey,
		BaseURL:      active.BaseURL,
		ModelName:    active.ModelName,
	}
}
