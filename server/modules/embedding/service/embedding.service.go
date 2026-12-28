package service

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"kancil/server/core/agent"
	"kancil/server/core/embedding"
	"kancil/server/core/sysinfo"
	"kancil/server/core/vector"
	settingsModel "kancil/server/modules/settings/model"
	setupmodel "kancil/server/modules/setup/model"
	setupservice "kancil/server/modules/setup/service"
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
	DeviceSpecs      sysinfo.DeviceSpecs        `json:"device_specs"`
	AIRecommendation embedding.AIRecommendation `json:"ai_recommendation"`
	Models           []embedding.EnrichedModel  `json:"models"`
}

// Service manages embedding catalog inspection, hardware-aware recommendation, and local model downloads.
type Service struct {
	db          *gorm.DB
	embedder    embedding.Embedder
	vectorStore *vector.SQLiteVectorStore
	webFS       fs.FS
}

// New creates a new embedding Service.
func New(db *gorm.DB, embedder embedding.Embedder, vectorStore *vector.SQLiteVectorStore, webFS fs.FS) *Service {
	return &Service{
		db:          db,
		embedder:    embedder,
		vectorStore: vectorStore,
		webFS:       webFS,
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
	rec, ok := s.loadCachedRecommendation(ctx, req.Language, catalog)
	if !ok {
		rec = embedding.RecommendModel(ctx, specs, catalog, providerCfg, req.UseCase, req.Language)
		s.saveCachedRecommendation(ctx, req.Language, rec)
	}

	enriched := make([]embedding.EnrichedModel, 0, len(catalog))
	for _, m := range catalog {
		downloaded := false
		if s.embedder != nil {
			downloaded = s.embedder.IsModelDownloaded(m.ID)
		}
		enriched = append(enriched, embedding.EnrichedModel{
			ID:            m.ID,
			Label:         fmt.Sprintf("%s (%s)", m.ID, m.Size),
			NotesKey:      m.NotesKey,
			Status:        embedding.EvaluateCompatibility(m, specs),
			IsRecommended: m.ID == rec.RecommendedModelID,
			IsDownloaded:  downloaded,
			Metadata:      m,
		})
	}

	return &CatalogResponse{
		DeviceSpecs:      specs,
		AIRecommendation: rec,
		Models:           enriched,
	}, nil
}

// DownloadModel downloads and initializes the selected local embedding model and syncs its vector_dim to Pure-Go SQLite.
func (s *Service) DownloadModel(ctx context.Context, modelID string) (int, error) {
	if s.embedder == nil {
		return 0, fmt.Errorf("embedding service is not initialized")
	}
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		modelID = embedding.DefaultModelID
	}

	vectorDim := 0
	catalog, err := embedding.LoadCatalog(s.webFS)
	if err == nil && len(catalog) > 0 {
		found := false
		for _, m := range catalog {
			if m.ID == modelID {
				found = true
				vectorDim = m.VectorDim
				break
			}
		}
		if !found {
			return 0, fmt.Errorf("unknown embedding model %q", modelID)
		}
	}

	if err := s.embedder.DownloadAndInitModel(ctx, modelID); err != nil {
		return 0, err
	}
	if vectorDim > 0 {
		s.embedder.SetDimensions(vectorDim)
	} else {
		vectorDim = s.embedder.Dimensions()
	}

	if s.vectorStore != nil {
		s.vectorStore.SetVectorConfig(vectorDim, modelID)
	}

	if s.db != nil {
		for k, v := range map[string]string{
			"embedding_model_id":   modelID,
			"embedding_vector_dim": strconv.Itoa(vectorDim),
		} {
			_ = s.db.WithContext(ctx).Save(&settingsModel.Setting{Key: k, Value: v}).Error
		}
	}

	s.reindexStoredSkills(ctx, vectorDim, modelID)

	return vectorDim, nil
}

func (s *Service) reindexStoredSkills(ctx context.Context, vectorDim int, modelID string) {
	if s.db == nil || s.embedder == nil || !s.embedder.IsReady() || s.vectorStore == nil {
		return
	}

	var skills []setupmodel.Skill
	if err := s.db.WithContext(ctx).Find(&skills).Error; err != nil || len(skills) == 0 {
		return
	}

	for _, sk := range skills {
		if sk.VectorSynced && sk.VectorDim == vectorDim && sk.VectorModelID == modelID {
			continue
		}
		var entryContent string
		if sk.EntryFile != "" {
			if raw, err := os.ReadFile(sk.EntryFile); err == nil {
				entryContent = string(raw)
			}
		}
		var tags []string
		for _, t := range strings.Split(sk.Tags, ",") {
			if trimmed := strings.TrimSpace(t); trimmed != "" {
				tags = append(tags, trimmed)
			}
		}
		docText, metaJSON := setupservice.BuildSkillVectorDoc(
			sk.Name,
			sk.Slug,
			sk.Category,
			tags,
			sk.Description,
			entryContent,
			sk.StoragePath,
			sk.EntryFile,
			sk.FileCount,
		)
		vec, err := s.embedder.EmbedSingle(ctx, docText)
		if err != nil || len(vec) == 0 {
			continue
		}
		if _, upErr := s.vectorStore.Upsert(ctx, vector.UpsertInput{
			Namespace:    "skills",
			SourceID:     "skill:" + sk.Slug,
			Content:      docText,
			MetadataJSON: metaJSON,
			Vector:       vec,
		}); upErr != nil {
			continue
		}
		_ = s.db.WithContext(ctx).Model(&setupmodel.Skill{}).Where("id = ?", sk.ID).Updates(map[string]any{
			"vector_dim":      len(vec),
			"vector_model_id": modelID,
			"vector_synced":   true,
		}).Error
	}
}

func (s *Service) resolveProviderConfig(req RecommendRequest) agent.ProviderConfig {
	if strings.TrimSpace(req.ProviderType) != "" {
		apiKey := strings.TrimSpace(req.APIKey)
		if apiKey == "" && s.db != nil {
			var active setupmodel.AIProvider
			if s.db.WithContext(context.Background()).Where("is_active = ? AND provider_type = ?", true, req.ProviderType).Order("id desc").First(&active).Error == nil {
				apiKey = active.APIKey
			}
		}
		return agent.ProviderConfig{
			ProviderType: req.ProviderType,
			APIKey:       apiKey,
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

func (s *Service) loadCachedRecommendation(ctx context.Context, langCode string, catalog []embedding.CatalogModel) (embedding.AIRecommendation, bool) {
	if s.db == nil {
		return embedding.AIRecommendation{}, false
	}
	targetLang := strings.ToLower(strings.TrimSpace(langCode))
	if targetLang == "" {
		targetLang = "en"
	}

	var rows []settingsModel.Setting
	if err := s.db.WithContext(ctx).Where("key IN ?", []string{
		"embedding_rec_lang",
		"embedding_rec_model_id",
		"embedding_rec_alt_id",
		"embedding_rec_reason",
		"embedding_rec_by",
	}).Find(&rows).Error; err != nil {
		return embedding.AIRecommendation{}, false
	}

	m := make(map[string]string, len(rows))
	for _, r := range rows {
		m[r.Key] = r.Value
	}
	if m["embedding_rec_lang"] != targetLang || m["embedding_rec_model_id"] == "" {
		return embedding.AIRecommendation{}, false
	}
	valid := false
	for _, c := range catalog {
		if c.ID == m["embedding_rec_model_id"] {
			valid = true
			break
		}
	}
	if !valid {
		return embedding.AIRecommendation{}, false
	}
	return embedding.AIRecommendation{
		RecommendedModelID: m["embedding_rec_model_id"],
		AlternativeModelID: m["embedding_rec_alt_id"],
		Reason:             m["embedding_rec_reason"],
		GeneratedBy:        m["embedding_rec_by"],
	}, true
}

func (s *Service) saveCachedRecommendation(ctx context.Context, langCode string, rec embedding.AIRecommendation) {
	if s.db == nil || rec.RecommendedModelID == "" {
		return
	}
	targetLang := strings.ToLower(strings.TrimSpace(langCode))
	if targetLang == "" {
		targetLang = "en"
	}
	for k, v := range map[string]string{
		"embedding_rec_lang":     targetLang,
		"embedding_rec_model_id": rec.RecommendedModelID,
		"embedding_rec_alt_id":   rec.AlternativeModelID,
		"embedding_rec_reason":   rec.Reason,
		"embedding_rec_by":       rec.GeneratedBy,
	} {
		_ = s.db.WithContext(ctx).Save(&settingsModel.Setting{Key: k, Value: v}).Error
	}
}
