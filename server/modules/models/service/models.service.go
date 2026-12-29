package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"kancil/server/core/agent"
	"kancil/server/modules/models/model"
	settingsModel "kancil/server/modules/settings/model"
	setupModel "kancil/server/modules/setup/model"
)

// Service manages multi-provider configs, custom model routers, and orchestrator settings in master.db.
type Service struct {
	db *gorm.DB
}

// New creates a models Service.
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

func newUUIDv7() string {
	if u, err := uuid.NewV7(); err == nil {
		return u.String()
	}
	return uuid.NewString()
}

// ListProviders returns configured AIProvider records (optionally filtered by provider_type)
// and cleans up any legacy duplicate (provider_type, api_key) rows.
func (s *Service) ListProviders(ctx context.Context, providerType ...string) ([]model.ProviderConfigDTO, error) {
	var rows []setupModel.AIProvider
	q := s.db.WithContext(ctx).Order("is_active desc, id desc")
	filterType := ""
	if len(providerType) > 0 {
		filterType = strings.TrimSpace(providerType[0])
	}
	if filterType != "" {
		q = q.Where("provider_type = ?", filterType)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	var duplicateIDs []uint
	kept := make([]setupModel.AIProvider, 0, len(rows))
	for _, r := range rows {
		key := strings.ToLower(strings.TrimSpace(r.ProviderType)) + "::" + strings.TrimSpace(r.APIKey)
		if strings.TrimSpace(r.APIKey) != "" && seen[key] {
			duplicateIDs = append(duplicateIDs, r.ID)
			continue
		}
		seen[key] = true
		kept = append(kept, r)
	}
	if len(duplicateIDs) > 0 {
		_ = s.db.WithContext(ctx).Delete(&setupModel.AIProvider{}, duplicateIDs).Error
	}

	// Return in ascending ID order
	out := make([]model.ProviderConfigDTO, 0, len(kept))
	// Normalize any legacy onboarding row whose label still mirrors the raw provider name
	for i := len(kept) - 1; i >= 0; i-- {
		r := kept[i]
		if strings.TrimSpace(r.ModelName) != "" && isLegacyOnboardingLabel(r.ProviderType, r.Label) {
			r.Label = "From Onboarding"
			_ = s.db.WithContext(ctx).Model(&setupModel.AIProvider{}).Where("id = ?", r.ID).Update("label", "From Onboarding").Error
		}
		out = append(out, model.ProviderConfigDTO{
			ID:           r.ID,
			ProviderType: r.ProviderType,
			Label:        r.Label,
			BaseURL:      r.BaseURL,
			ModelName:    r.ModelName,
			IsActive:     r.IsActive,
			HasAPIKey:    strings.TrimSpace(r.APIKey) != "",
		})
	}
	return out, nil
}

func isLegacyOnboardingLabel(providerType, label string) bool {
	trimmed := strings.ToLower(strings.TrimSpace(label))
	if trimmed == "" || trimmed == strings.ToLower(strings.TrimSpace(providerType)) {
		return true
	}
	legacyNames := map[string]bool{
		"openai": true, "anthropic": true, "gemini": true, "deepseek": true,
		"command code": true, "groq": true, "mistral": true, "xai (grok)": true,
		"openrouter": true, "together ai": true, "perplexity": true, "openai compatible": true,
	}
	return legacyNames[trimmed]
}

// SaveProvider creates a new provider account (when ID == 0) or updates an existing account (when ID > 0) without disabling others.
func (s *Service) SaveProvider(ctx context.Context, req model.SaveProviderConfigRequest) (model.ProviderConfigDTO, error) {
	pt := strings.TrimSpace(req.ProviderType)
	if pt == "" {
		return model.ProviderConfigDTO{}, errors.New("provider_type is required")
	}

	var row setupModel.AIProvider
	if req.ID > 0 {
		if err := s.db.WithContext(ctx).First(&row, "id = ?", req.ID).Error; err != nil {
			return model.ProviderConfigDTO{}, err
		}
		if strings.TrimSpace(req.Label) != "" {
			row.Label = strings.TrimSpace(req.Label)
		}
		if strings.TrimSpace(req.APIKey) != "" {
			row.APIKey = strings.TrimSpace(req.APIKey)
		}
		row.BaseURL = strings.TrimSpace(req.BaseURL)
		row.ModelName = strings.TrimSpace(req.ModelName)
		row.IsActive = req.IsActive
		if err := s.db.WithContext(ctx).Save(&row).Error; err != nil {
			return model.ProviderConfigDTO{}, err
		}
	} else {
		cleanKey := strings.TrimSpace(req.APIKey)
		if cleanKey != "" {
			var existing setupModel.AIProvider
			if err := s.db.WithContext(ctx).
				Where("provider_type = ? AND api_key = ?", pt, cleanKey).
				First(&existing).Error; err == nil && existing.ID > 0 {
				if strings.TrimSpace(req.Label) != "" {
					existing.Label = strings.TrimSpace(req.Label)
				}
				existing.BaseURL = strings.TrimSpace(req.BaseURL)
				existing.IsActive = req.IsActive
				if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
					return model.ProviderConfigDTO{}, err
				}
				row = existing
			}
		}
		if row.ID == 0 {
			row = setupModel.AIProvider{
				ProviderType: pt,
				Label:        strings.TrimSpace(req.Label),
				APIKey:       cleanKey,
				BaseURL:      strings.TrimSpace(req.BaseURL),
				ModelName:    strings.TrimSpace(req.ModelName),
				IsActive:     req.IsActive,
			}
			if row.Label == "" {
				row.Label = pt
			}
			if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
				return model.ProviderConfigDTO{}, err
			}
		}
	}

	return model.ProviderConfigDTO{
		ID:           row.ID,
		ProviderType: row.ProviderType,
		Label:        row.Label,
		BaseURL:      row.BaseURL,
		ModelName:    row.ModelName,
		IsActive:     row.IsActive,
		HasAPIKey:    strings.TrimSpace(row.APIKey) != "",
	}, nil
}

// DeleteProvider removes a provider account by ID.
func (s *Service) DeleteProvider(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Delete(&setupModel.AIProvider{}, "id = ?", id).Error
}

func testProviderConfig(ctx context.Context, cfg agent.ProviderConfig) agent.ConnectionTestResult {
	cfg.ProviderType = strings.TrimSpace(cfg.ProviderType)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	cfg.ModelName = strings.TrimSpace(cfg.ModelName)

	if cfg.ModelName == "" {
		models, errMsg := agent.ListProviderModels(ctx, cfg)
		if errMsg != "" {
			return agent.ConnectionTestResult{
				Connected: false,
				Error:     errMsg,
			}
		}
		if len(models) > 0 {
			cfg.ModelName = models[0]
		}
	}
	if cfg.ModelName == "" {
		return agent.ConnectionTestResult{
			Connected: false,
			Error:     "model_required",
		}
	}
	return agent.TestProviderConnection(ctx, cfg)
}

// TestProvider tests connectivity for a specific saved AIProvider record.
func (s *Service) TestProvider(ctx context.Context, id uint) (agent.ConnectionTestResult, error) {
	var row setupModel.AIProvider
	if err := s.db.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		return agent.ConnectionTestResult{}, err
	}
	return testProviderConfig(ctx, agent.ProviderConfig{
		ProviderType: row.ProviderType,
		APIKey:       row.APIKey,
		BaseURL:      row.BaseURL,
		ModelName:    row.ModelName,
	}), nil
}

// TestDraftProvider tests unsaved provider credentials entered in the Add Account modal.
func (s *Service) TestDraftProvider(ctx context.Context, req model.SaveProviderConfigRequest) agent.ConnectionTestResult {
	return testProviderConfig(ctx, agent.ProviderConfig{
		ProviderType: req.ProviderType,
		APIKey:       req.APIKey,
		BaseURL:      req.BaseURL,
		ModelName:    req.ModelName,
	})
}

// ListRouters returns all custom routers with their ordered model entries.
func (s *Service) ListRouters(ctx context.Context) ([]model.ModelRouter, error) {
	var routers []model.ModelRouter
	if err := s.db.WithContext(ctx).
		Preload("Entries", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc, created_at asc")
		}).
		Order("sort_order asc, created_at asc").
		Find(&routers).Error; err != nil {
		return nil, err
	}
	return routers, nil
}

func normalizeFallbackMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "router", "orchestrator":
		return strings.ToLower(strings.TrimSpace(mode))
	default:
		return "error"
	}
}

const (
	maxRouterPromptLen          = 500
	maxGeneratedRouterPromptLen = 480
)

func validateRouterPromptLength(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > maxRouterPromptLen {
		return "", fmt.Errorf("system prompt must not exceed %d characters", maxRouterPromptLen)
	}
	return trimmed, nil
}

// ClampGeneratedRouterPrompt normalizes whitespace and clamps AI-generated router prompts to maxRunes,
// preferring the nearest sentence or word boundary when truncating.
func ClampGeneratedRouterPrompt(text string, maxRunes int) string {
	collapsed := strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
	if maxRunes <= 0 || utf8.RuneCountInString(collapsed) <= maxRunes {
		return collapsed
	}
	runes := []rune(collapsed)
	candidate := string(runes[:maxRunes])
	// Prefer a clean sentence end after at least ~240 runes so we land near the 300-480 target range.
	minBoundary := maxRunes / 2
	if minBoundary > 240 {
		minBoundary = 240
	}
	bestEnd := -1
	for i := len([]rune(candidate)) - 1; i >= minBoundary; i-- {
		switch runes[i] {
		case '.', '!', '?', '。', '！', '？':
			bestEnd = i + 1
		}
		if bestEnd > 0 {
			break
		}
	}
	if bestEnd > 0 {
		return strings.TrimSpace(string(runes[:bestEnd]))
	}
	if idx := strings.LastIndex(candidate, " "); idx > minBoundary {
		return strings.TrimRight(strings.TrimSpace(candidate[:idx]), ",;:-")
	}
	return strings.TrimSpace(candidate)
}

// CreateRouter creates a new named router profile.
func (s *Service) CreateRouter(ctx context.Context, req model.CreateRouterRequest) (model.ModelRouter, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.ModelRouter{}, errors.New("router name is required")
	}
	systemPrompt, err := validateRouterPromptLength(req.SystemPrompt)
	if err != nil {
		return model.ModelRouter{}, err
	}
	var count int64
	_ = s.db.WithContext(ctx).Model(&model.ModelRouter{}).Count(&count).Error
	r := model.ModelRouter{
		ID:               newUUIDv7(),
		Name:             name,
		SystemPrompt:     systemPrompt,
		FallbackMode:     normalizeFallbackMode(req.FallbackMode),
		FallbackRouterID: strings.TrimSpace(req.FallbackRouterID),
		SortOrder:        int(count),
		Entries:          []model.ModelRouterEntry{},
	}
	if err := s.db.WithContext(ctx).Create(&r).Error; err != nil {
		return model.ModelRouter{}, err
	}
	return r, nil
}

// UpdateRouter updates a router's name, system prompt, and fallback strategy.
func (s *Service) UpdateRouter(ctx context.Context, id string, req model.UpdateRouterRequest) (model.ModelRouter, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.ModelRouter{}, errors.New("router name is required")
	}
	systemPrompt, err := validateRouterPromptLength(req.SystemPrompt)
	if err != nil {
		return model.ModelRouter{}, err
	}
	var r model.ModelRouter
	if err := s.db.WithContext(ctx).First(&r, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return model.ModelRouter{}, err
	}
	r.Name = name
	r.SystemPrompt = systemPrompt
	if strings.TrimSpace(req.FallbackMode) != "" {
		r.FallbackMode = normalizeFallbackMode(req.FallbackMode)
		if r.FallbackMode == "router" {
			target := strings.TrimSpace(req.FallbackRouterID)
			if target == r.ID {
				return model.ModelRouter{}, errors.New("fallback router cannot reference itself")
			}
			r.FallbackRouterID = target
		} else {
			r.FallbackRouterID = ""
		}
	}
	if err := s.db.WithContext(ctx).Save(&r).Error; err != nil {
		return model.ModelRouter{}, err
	}
	_ = s.db.WithContext(ctx).Where("router_id = ?", r.ID).Order("sort_order asc, created_at asc").Find(&r.Entries).Error
	return r, nil
}

// DeleteRouter removes a router and all its model entries.
func (s *Service) DeleteRouter(ctx context.Context, id string) error {
	rid := strings.TrimSpace(id)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("router_id = ?", rid).Delete(&model.ModelRouterEntry{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.ModelRouter{}, "id = ?", rid).Error
	})
}

// AddRouterEntry adds an active provider account's model + effort level to a router.
func (s *Service) AddRouterEntry(ctx context.Context, routerID string, req model.AddRouterEntryRequest) (model.ModelRouterEntry, error) {
	rid := strings.TrimSpace(routerID)
	pt := strings.TrimSpace(req.ProviderType)
	mn := strings.TrimSpace(req.ModelName)
	if rid == "" || (pt == "" && req.ProviderID == 0) || mn == "" {
		return model.ModelRouterEntry{}, errors.New("router_id, provider, and model_name are required")
	}

	var prov setupModel.AIProvider
	if req.ProviderID > 0 {
		if err := s.db.WithContext(ctx).Where("id = ? AND is_active = ?", req.ProviderID, true).First(&prov).Error; err != nil {
			return model.ModelRouterEntry{}, errors.New("selected provider account is not active")
		}
		pt = prov.ProviderType
	} else if err := s.db.WithContext(ctx).Where("provider_type = ? AND is_active = ?", pt, true).First(&prov).Error; err != nil {
		return model.ModelRouterEntry{}, errors.New("selected provider is not active")
	}

	effort := strings.ToLower(strings.TrimSpace(req.EffortLevel))
	if effort == "" {
		effort = "medium"
	}
	var count int64
	_ = s.db.WithContext(ctx).Model(&model.ModelRouterEntry{}).Where("router_id = ?", rid).Count(&count).Error

	entry := model.ModelRouterEntry{
		ID:           newUUIDv7(),
		RouterID:     rid,
		ProviderID:   prov.ID,
		ProviderType: pt,
		ModelName:    mn,
		EffortLevel:  effort,
		SortOrder:    int(count),
	}
	if err := s.db.WithContext(ctx).Create(&entry).Error; err != nil {
		return model.ModelRouterEntry{}, err
	}
	return entry, nil
}

// DeleteRouterEntry removes a model entry from a router.
func (s *Service) DeleteRouterEntry(ctx context.Context, routerID, entryID string) error {
	return s.db.WithContext(ctx).
		Where("id = ? AND router_id = ?", strings.TrimSpace(entryID), strings.TrimSpace(routerID)).
		Delete(&model.ModelRouterEntry{}).Error
}

// ReorderRouterEntries updates sort_order for all entries in a router.
func (s *Service) ReorderRouterEntries(ctx context.Context, routerID string, req model.ReorderRouterEntriesRequest) error {
	rid := strings.TrimSpace(routerID)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for idx, id := range req.EntryIDs {
			if err := tx.Model(&model.ModelRouterEntry{}).
				Where("id = ? AND router_id = ?", strings.TrimSpace(id), rid).
				Update("sort_order", idx).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetOrchestratorSetting returns the configured orchestrator provider, model, and effort level.
func (s *Service) GetOrchestratorSetting(ctx context.Context) (model.OrchestratorSettingDTO, error) {
	var dto model.OrchestratorSettingDTO
	read := func(key string) string {
		var row settingsModel.Setting
		if err := s.db.WithContext(ctx).First(&row, "key = ?", key).Error; err == nil {
			return strings.TrimSpace(row.Value)
		}
		return ""
	}
	pid, _ := strconv.ParseUint(read("orchestrator_provider_id"), 10, 64)
	dto.ProviderID = uint(pid)
	dto.ProviderType = read("orchestrator_provider_type")
	dto.ModelName = read("orchestrator_model_name")
	dto.EffortLevel = read("orchestrator_effort")
	if dto.EffortLevel == "" {
		dto.EffortLevel = "low"
	}
	if dto.ModelName == "" || dto.ProviderID == 0 {
		var activeProv setupModel.AIProvider
		if err := s.db.WithContext(ctx).Where("is_active = ?", true).Order("id desc").First(&activeProv).Error; err == nil {
			if dto.ProviderID == 0 {
				dto.ProviderID = activeProv.ID
			}
			if dto.ProviderType == "" {
				dto.ProviderType = activeProv.ProviderType
			}
			if dto.ModelName == "" {
				dto.ModelName = strings.TrimSpace(activeProv.ModelName)
			}
		}
	}
	if dto.ModelName == "" {
		var entry model.ModelRouterEntry
		if err := s.db.WithContext(ctx).
			Where("(provider_id = ? OR provider_type = ?) AND model_name <> ''", dto.ProviderID, dto.ProviderType).
			Order("sort_order asc, created_at asc").
			First(&entry).Error; err == nil {
			dto.ModelName = strings.TrimSpace(entry.ModelName)
		} else if err := s.db.WithContext(ctx).
			Where("model_name <> ''").
			Order("sort_order asc, created_at asc").
			First(&entry).Error; err == nil {
			dto.ModelName = strings.TrimSpace(entry.ModelName)
		}
	}
	return dto, nil
}

func (s *Service) resolveAIProviderForHelper(ctx context.Context) (setupModel.AIProvider, string, error) {
	orch, _ := s.GetOrchestratorSetting(ctx)
	var prov setupModel.AIProvider
	hasProv := false
	if orch.ProviderID > 0 {
		var p setupModel.AIProvider
		if err := s.db.WithContext(ctx).First(&p, "id = ? AND is_active = ?", orch.ProviderID, true).Error; err == nil &&
			(strings.TrimSpace(p.APIKey) != "" || p.ProviderType == string(agent.ProviderOpenAICompatible)) {
			prov = p
			hasProv = true
		}
	}
	if !hasProv {
		if err := s.db.WithContext(ctx).Where("is_active = ?", true).Order("id desc").First(&prov).Error; err != nil {
			return setupModel.AIProvider{}, "", errors.New("no active provider available")
		}
	}

	mName := strings.TrimSpace(orch.ModelName)
	if mName == "" {
		mName = strings.TrimSpace(prov.ModelName)
	}
	if mName == "" {
		var entry model.ModelRouterEntry
		if err := s.db.WithContext(ctx).
			Where("(provider_id = ? OR provider_type = ?) AND model_name <> ''", prov.ID, prov.ProviderType).
			Order("sort_order asc, created_at asc").
			First(&entry).Error; err == nil {
			mName = strings.TrimSpace(entry.ModelName)
		}
	}
	if mName == "" {
		var other setupModel.AIProvider
		if err := s.db.WithContext(ctx).
			Where("is_active = ? AND model_name <> ''", true).
			Order("id desc").
			First(&other).Error; err == nil {
			prov = other
			mName = strings.TrimSpace(other.ModelName)
		}
	}
	if mName == "" {
		modelsList, listErr := agent.ListProviderModels(ctx, agent.ProviderConfig{
			ProviderType: prov.ProviderType,
			APIKey:       prov.APIKey,
			BaseURL:      prov.BaseURL,
		})
		if len(modelsList) > 0 {
			mName = strings.TrimSpace(modelsList[0])
		} else if listErr != "" {
			return setupModel.AIProvider{}, "", errors.New(listErr)
		}
	}
	if mName == "" {
		return setupModel.AIProvider{}, "", errors.New("no model configured for active provider; please select an orchestrator model in Models > Setting")
	}
	return prov, mName, nil
}

// GenerateRouterName generates a concise, unique router category name from the router prompt or context.
func (s *Service) GenerateRouterName(ctx context.Context, req model.RouterAIRequest) (string, error) {
	prov, modelName, err := s.resolveAIProviderForHelper(ctx)
	if err != nil {
		return "", err
	}
	var dbNames []string
	_ = s.db.WithContext(ctx).Model(&model.ModelRouter{}).Pluck("name", &dbNames).Error

	llmCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: prov.ProviderType,
		APIKey:       prov.APIKey,
		BaseURL:      prov.BaseURL,
		ModelName:    modelName,
	})
	if err != nil {
		return "", err
	}
	return GenerateRouterNameWithModel(llmCtx, llm, req, dbNames)
}

// GenerateRouterNameWithModel generates a concise router category name and ensures it does not collide with
// req.ExistingNames or dbExisting.
func GenerateRouterNameWithModel(
	ctx context.Context,
	llm llms.Model,
	req model.RouterAIRequest,
	dbExisting []string,
) (string, error) {
	langName := agent.ResolveLanguageName(req.Language)
	forbiddenMap := make(map[string]string)
	var forbiddenList []string
	for _, raw := range append(append([]string{}, req.ExistingNames...), dbExisting...) {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := forbiddenMap[key]; !exists {
			forbiddenMap[key] = trimmed
			forbiddenList = append(forbiddenList, trimmed)
		}
	}

	avoidClause := ""
	if len(forbiddenList) > 0 {
		avoidClause = fmt.Sprintf(
			"\nAlready existing router names (STRICTLY forbidden — do NOT reuse or slightly vary any of these): %s",
			strings.Join(forbiddenList, ", "),
		)
	}

	prompt := fmt.Sprintf(
		"Generate a short, clear 1-3 word router category name (for example: Coding, Deep Research, Learning, DevOps, Writing) in %s based on this routing context:\nName hint: %s\nDescription: %s%s\nReply ONLY with a unique router name not in the existing list, without quotes or explanation.",
		langName,
		strings.TrimSpace(req.Name),
		strings.TrimSpace(req.SystemPrompt),
		avoidClause,
	)

	resp, err := agent.GeneratePromptWithRetry(
		ctx,
		llm,
		prompt,
		agent.FastCallOptions(1024, llms.WithTemperature(0.6)),
		[]llms.CallOption{llms.WithMaxTokens(2048), llms.WithTemperature(0.6)},
	)
	if err != nil {
		return "", err
	}
	clean := cleanGeneratedRouterName(resp)
	if clean == "" {
		return "", errors.New("model returned an empty router name")
	}

	if _, taken := forbiddenMap[strings.ToLower(clean)]; taken {
		retryPrompt := prompt + fmt.Sprintf(
			"\nIMPORTANT: %q is already taken. Invent a completely different, fresh 1-3 word router name.",
			clean,
		)
		retryResp, retryErr := agent.GeneratePromptWithRetry(
			ctx,
			llm,
			retryPrompt,
			agent.FastCallOptions(1024, llms.WithTemperature(0.85)),
			[]llms.CallOption{llms.WithMaxTokens(2048), llms.WithTemperature(0.85)},
		)
		if retryErr == nil {
			if candidate := cleanGeneratedRouterName(retryResp); candidate != "" {
				clean = candidate
			}
		}
		if _, stillTaken := forbiddenMap[strings.ToLower(clean)]; stillTaken {
			base := clean
			for n := 2; n < 1000; n++ {
				alt := fmt.Sprintf("%s %d", base, n)
				if _, ok := forbiddenMap[strings.ToLower(alt)]; !ok {
					clean = alt
					break
				}
			}
		}
	}
	return clean, nil
}

func cleanGeneratedRouterName(resp string) string {
	firstLine := strings.Split(strings.TrimSpace(resp), "\n")[0]
	return strings.Trim(strings.TrimSpace(firstLine), "\"'`*.")
}

// ImproveRouterPrompt generates or refines a router system prompt using Router Name and any draft prompt.
func (s *Service) ImproveRouterPrompt(ctx context.Context, req model.RouterAIRequest) (string, error) {
	rawName := strings.TrimSpace(req.Name)
	rawPrompt := strings.TrimSpace(req.SystemPrompt)
	if rawName == "" && len(rawPrompt) < 10 {
		return "", errors.New("please enter a router name or at least 10 characters first")
	}
	prov, modelName, err := s.resolveAIProviderForHelper(ctx)
	if err != nil {
		return "", err
	}
	llmCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: prov.ProviderType,
		APIKey:       prov.APIKey,
		BaseURL:      prov.BaseURL,
		ModelName:    modelName,
	})
	if err != nil {
		return "", err
	}
	return ImprovePromptWithModel(llmCtx, llm, rawName, rawPrompt, req.Language)
}

// ImprovePromptWithModel runs the prompt-rewrite call against the provided LLM and enforces non-empty,
// modified, 300-480 character output.
func ImprovePromptWithModel(ctx context.Context, llm llms.Model, rawName, rawPrompt, language string) (string, error) {
	trimmedName := strings.TrimSpace(rawName)
	trimmedPrompt := strings.TrimSpace(rawPrompt)
	if trimmedName == "" && len(trimmedPrompt) < 10 {
		return "", errors.New("please enter a router name or at least 10 characters first")
	}
	langName := agent.ResolveLanguageName(language)
	routerLabel := nonEmpty(trimmedName, "Custom Router")

	var prompt string
	if trimmedPrompt == "" {
		prompt = fmt.Sprintf(
			"Write a concise LLM router system prompt in %s specifically tailored to router name %q.\nDefine which user requests should route to %q, what approach or tools the specialist should prioritize, and how it should respond.\nConstraints: Write 2-3 crisp sentences targeting around 300 characters and strictly between 300 and 480 characters total (never exceed 480 characters).\nReply ONLY with the system prompt text in %s, without wrapping quotes or meta-commentary.",
			langName, routerLabel, routerLabel, langName,
		)
	} else {
		prompt = fmt.Sprintf(
			"Rewrite and improve this LLM router system prompt in %s for router name %q so it clearly defines which user tasks should route here, what tools or workflow to prioritize, and how to respond.\nDraft prompt:\n%s\nConstraints: Expand brief notes or condense verbose drafts into 2-3 crisp sentences targeting around 300 characters and strictly between 300 and 480 characters total (never exceed 480 characters).\nReply ONLY with the improved system prompt text in %s, without repeating the short draft verbatim, wrapping quotes, or meta-commentary.",
			langName, routerLabel, trimmedPrompt, langName,
		)
	}

	clean, err := agent.GeneratePromptWithRetry(
		ctx,
		llm,
		prompt,
		agent.FastCallOptions(2048, llms.WithTemperature(0.35)),
		[]llms.CallOption{llms.WithMaxTokens(3072), llms.WithTemperature(0.35)},
	)
	if err != nil {
		return "", err
	}
	clean = cleanAndClampGeneratedPrompt(clean)
	if clean == "" {
		return "", errors.New("model returned an empty system prompt")
	}
	normalizedDraft := cleanAndClampGeneratedPrompt(trimmedPrompt)
	if trimmedPrompt != "" && strings.EqualFold(clean, normalizedDraft) {
		retry, retryErr := agent.GeneratePromptWithRetry(
			ctx,
			llm,
			prompt+"\nImportant: Do NOT repeat the draft text verbatim; rewrite it completely in "+langName+" (300-480 characters).",
			agent.FastCallOptions(2048, llms.WithTemperature(0.6)),
			[]llms.CallOption{llms.WithMaxTokens(3072), llms.WithTemperature(0.6)},
		)
		if retryErr == nil {
			retry = cleanAndClampGeneratedPrompt(retry)
			if retry != "" && !strings.EqualFold(retry, normalizedDraft) {
				return retry, nil
			}
		}
		return "", errors.New("model returned an unchanged system prompt")
	}
	return clean, nil
}

func cleanAndClampGeneratedPrompt(raw string) string {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	trimmed = strings.Trim(strings.TrimSpace(trimmed), "\"'")
	return ClampGeneratedRouterPrompt(trimmed, maxGeneratedRouterPromptLen)
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

// SaveOrchestratorSetting persists the orchestrator model configuration in settings.
func (s *Service) SaveOrchestratorSetting(ctx context.Context, dto model.OrchestratorSettingDTO) (model.OrchestratorSettingDTO, error) {
	effort := strings.ToLower(strings.TrimSpace(dto.EffortLevel))
	if effort == "" {
		effort = "low"
	}
	pairs := map[string]string{
		"orchestrator_provider_id":   strconv.FormatUint(uint64(dto.ProviderID), 10),
		"orchestrator_provider_type": strings.TrimSpace(dto.ProviderType),
		"orchestrator_model_name":    strings.TrimSpace(dto.ModelName),
		"orchestrator_effort":        effort,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for k, v := range pairs {
			row := settingsModel.Setting{Key: k, Value: v}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "key"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
			}).Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return model.OrchestratorSettingDTO{}, err
	}
	dto.EffortLevel = effort
	return dto, nil
}
