package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/tmc/langchaingo/llms"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kancil/server/core/agent"
	"kancil/server/core/embedding"
	"kancil/server/core/vector"
	settingsModel "kancil/server/modules/settings/model"
	settingsService "kancil/server/modules/settings/service"
	"kancil/server/modules/setup/model"
)

const (
	settingOnboardingCompleted = "onboarding_completed"
	settingOnboardingStep      = "onboarding_step"
	settingPasswordEnabled     = "password_enabled"
	settingPasswordHash        = "password_hash"
	settingPersonaName         = "persona_name"
	settingPersonaPrompt       = "persona_prompt"
	settingDefaultLanguage     = "default_language"
	settingEmbeddingModelID    = "embedding_model_id"
	settingEmbeddingVectorDim  = "embedding_vector_dim"
	settingOnboardingSummary   = "onboarding_summary"
	maxImportFileBytes         = 2 << 20 // 2 MiB per file
)

// Service encapsulates onboarding, import parsing, AI summary generation, and setup persistence.
type Service struct {
	db          *gorm.DB
	settings    *settingsService.Service
	embedder    embedding.Embedder
	vectorStore *vector.SQLiteVectorStore
	storageDir  string
}

// New creates a new setup Service.
func New(db *gorm.DB, embedder embedding.Embedder, vectorStore ...*vector.SQLiteVectorStore) *Service {
	var vs *vector.SQLiteVectorStore
	if len(vectorStore) > 0 {
		vs = vectorStore[0]
	}
	return &Service{
		db:          db,
		settings:    settingsService.New(db),
		embedder:    embedder,
		vectorStore: vs,
		storageDir:  "storage",
	}
}

// SetStorageDir overrides the base storage directory (primarily for tests).
func (s *Service) SetStorageDir(dir string) {
	if strings.TrimSpace(dir) != "" {
		s.storageDir = strings.TrimSpace(dir)
	}
}

func (s *Service) storageRoot() string {
	if strings.TrimSpace(s.storageDir) == "" {
		return "storage"
	}
	return s.storageDir
}

// GetStatus returns the current onboarding and access-protection state.
func (s *Service) GetStatus(ctx context.Context) (model.SetupStatusDTO, error) {
	settingsMap, err := s.settings.GetAll(ctx)
	if err != nil {
		return model.SetupStatusDTO{}, err
	}

	initialized := settingsMap[settingOnboardingCompleted] == "true"
	passwordRequired := settingsMap[settingPasswordEnabled] == "true" && settingsMap[settingPasswordHash] != ""

	var count int64
	if err := s.db.WithContext(ctx).Model(&model.AgentCustomization{}).Count(&count).Error; err != nil {
		return model.SetupStatusDTO{}, err
	}

	embedDim, _ := strconv.Atoi(settingsMap[settingEmbeddingVectorDim])
	embedModelID := settingsMap[settingEmbeddingModelID]
	if initialized {
		if embedDim <= 0 && s.embedder != nil {
			embedDim = s.embedder.Dimensions()
		}
		if embedModelID == "" && s.embedder != nil {
			embedModelID = s.embedder.ModelID()
		}
	}

	step, _ := strconv.Atoi(settingsMap[settingOnboardingStep])
	if step < 1 {
		step = 1
	}

	dto := model.SetupStatusDTO{
		Initialized:        initialized,
		OnboardingStep:     step,
		PasswordRequired:   passwordRequired,
		PersonaName:        settingsMap[settingPersonaName],
		PersonaPrompt:      settingsMap[settingPersonaPrompt],
		DefaultLanguage:    settingsMap[settingDefaultLanguage],
		EmbeddingModelID:   embedModelID,
		EmbeddingVectorDim: embedDim,
		ImportedCount:      count,
		EmbeddingReady:     s.embedder != nil && s.embedder.IsReady(),
		Summary:            settingsMap[settingOnboardingSummary],
	}

	if !initialized {
		items, loadErr := s.loadImportedItems(ctx)
		if loadErr == nil && len(items) > 0 {
			dto.ImportedItems = items
			if int64(len(items)) > count {
				dto.ImportedCount = int64(len(items))
			}
		}
	}

	var provider model.AIProvider
	if err := s.db.WithContext(ctx).Where("is_active = ?", true).Order("id desc").First(&provider).Error; err == nil {
		dto.ActiveProvider = &model.ProviderSummaryDTO{
			ProviderType: provider.ProviderType,
			Label:        provider.Label,
			ModelName:    provider.ModelName,
			BaseURL:      provider.BaseURL,
			HasAPIKey:    strings.TrimSpace(provider.APIKey) != "",
		}
	}

	return dto, nil
}

// TestConnection sends a short prompt to the selected model and verifies a reply.
func (s *Service) TestConnection(ctx context.Context, req model.TestConnectionRequest) agent.ConnectionTestResult {
	apiKey := s.resolveAPIKey(ctx, req.ProviderType, req.APIKey)
	return agent.TestProviderConnection(ctx, agent.ProviderConfig{
		ProviderType: req.ProviderType,
		APIKey:       apiKey,
		BaseURL:      req.BaseURL,
		ModelName:    req.ModelName,
	})
}

// ListModels fetches live available models for the selected provider.
func (s *Service) ListModels(ctx context.Context, req model.TestConnectionRequest) ([]string, string) {
	apiKey := s.resolveAPIKey(ctx, req.ProviderType, req.APIKey)
	return agent.ListProviderModels(ctx, agent.ProviderConfig{
		ProviderType: req.ProviderType,
		APIKey:       apiKey,
		BaseURL:      req.BaseURL,
	})
}

// GetEmbeddingStatus returns the current offline embedding model status.
func (s *Service) GetEmbeddingStatus() model.EmbeddingStatusDTO {
	if s.embedder == nil {
		return model.EmbeddingStatusDTO{
			Ready:      false,
			ModelID:    embedding.DefaultModelID,
			ModelPath:  "models/all-MiniLM-L6-v2",
			Dimensions: embedding.DefaultDim,
		}
	}
	return model.EmbeddingStatusDTO{
		Ready:      s.embedder.IsReady(),
		ModelID:    s.embedder.ModelID(),
		ModelPath:  s.embedder.ModelPath(),
		Dimensions: embedding.DefaultDim,
	}
}

// DownloadEmbeddingModel downloads and initializes the offline ONNX embedding model.
func (s *Service) DownloadEmbeddingModel(ctx context.Context) (model.EmbeddingStatusDTO, error) {
	if s.embedder == nil {
		return model.EmbeddingStatusDTO{}, errors.New("embedding service is not configured")
	}
	if err := s.embedder.DownloadAndInit(ctx); err != nil {
		return s.GetEmbeddingStatus(), err
	}
	return s.GetEmbeddingStatus(), nil
}

// GenerateSummary uses LangChainGo with the selected AI provider to summarize the user's setup.
// Falls back to a structured local summary if no API key is provided or the live call fails.
func (s *Service) GenerateSummary(ctx context.Context, req model.GenerateSummaryRequest) model.GenerateSummaryResponse {
	modelName := strings.TrimSpace(req.ModelName)
	req.APIKey = s.resolveAPIKey(ctx, req.ProviderType, req.APIKey)

	fallback := buildFallbackSummary(req, modelName)
	if strings.TrimSpace(req.APIKey) == "" &&
		!strings.EqualFold(req.ProviderType, string(agent.ProviderOpenAICompatible)) {
		return model.GenerateSummaryResponse{
			Summary:     fallback,
			GeneratedBy: "fallback",
			Warning:     "No API key provided; generated summary locally.",
		}
	}

	llmCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: req.ProviderType,
		APIKey:       req.APIKey,
		BaseURL:      req.BaseURL,
		ModelName:    modelName,
	})
	if err != nil {
		return model.GenerateSummaryResponse{
			Summary:     fallback,
			GeneratedBy: "fallback",
			Warning:     fmt.Sprintf("Provider initialization fallback: %v", err),
		}
	}

	prompt := buildSummaryPrompt(req, modelName)
	reply, err := generatePromptWithRetry(
		llmCtx,
		llm,
		prompt,
		fastCallOptions(2560, llms.WithTemperature(0.4)),
		[]llms.CallOption{llms.WithMaxTokens(4096), llms.WithTemperature(0.4)},
	)
	if err != nil || strings.TrimSpace(reply) == "" {
		warn := "Live AI call unavailable; generated summary locally."
		if err != nil {
			warn = fmt.Sprintf("Live AI call fallback: %v", err)
		}
		return model.GenerateSummaryResponse{
			Summary:     fallback,
			GeneratedBy: "fallback",
			Warning:     warn,
		}
	}

	return model.GenerateSummaryResponse{
		Summary:     strings.TrimSpace(reply),
		GeneratedBy: "ai",
	}
}

// SaveProgress persists partial onboarding step and field values into SQLite settings and draft tables.
func (s *Service) SaveProgress(ctx context.Context, req model.SaveProgressRequest) (model.SetupStatusDTO, error) {
	step := req.Step
	if step < 1 {
		step = 1
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pairs := map[string]string{
			settingOnboardingStep: strconv.Itoa(step),
		}
		if strings.TrimSpace(req.Language) != "" {
			pairs[settingDefaultLanguage] = strings.TrimSpace(req.Language)
		}
		if req.Step >= 5 && strings.TrimSpace(req.EmbeddingModelID) != "" {
			pairs[settingEmbeddingModelID] = strings.TrimSpace(req.EmbeddingModelID)
		}
		if req.Step >= 5 && req.EmbeddingVectorDim > 0 {
			pairs[settingEmbeddingVectorDim] = strconv.Itoa(req.EmbeddingVectorDim)
		}
		if req.Step >= 5 {
			pairs[settingPersonaName] = strings.TrimSpace(req.PersonaName)
			pairs[settingPersonaPrompt] = strings.TrimSpace(req.PersonaPrompt)
		}
		if req.Step >= 7 {
			if req.PasswordEnabled && len(req.NewPassword) >= 6 && req.NewPassword == req.ConfirmPassword {
				hash, hashErr := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
				if hashErr != nil {
					return fmt.Errorf("hash password: %w", hashErr)
				}
				pairs[settingPasswordEnabled] = "true"
				pairs[settingPasswordHash] = string(hash)
			} else if !req.PasswordEnabled {
				pairs[settingPasswordEnabled] = "false"
			}
		}

		for k, v := range pairs {
			if saveErr := tx.Save(&settingsModel.Setting{Key: k, Value: v}).Error; saveErr != nil {
				return saveErr
			}
		}

		if strings.TrimSpace(req.ProviderType) != "" && req.Step >= 3 {
			apiKey := strings.TrimSpace(req.APIKey)
			if apiKey == "" {
				var existing model.AIProvider
				if tx.Where("is_active = ? AND provider_type = ?", true, req.ProviderType).Order("id desc").First(&existing).Error == nil {
					apiKey = existing.APIKey
				}
			}
			if err := tx.Model(&model.AIProvider{}).Where("is_active = ?", true).Update("is_active", false).Error; err != nil {
				return err
			}
			var existingOnboarding model.AIProvider
			findErr := tx.Where("label = ? AND provider_type = ?", "From Onboarding", req.ProviderType).Order("id desc").First(&existingOnboarding).Error
			if findErr == nil && existingOnboarding.ID > 0 {
				if apiKey != "" {
					existingOnboarding.APIKey = apiKey
				}
				existingOnboarding.BaseURL = strings.TrimSpace(req.BaseURL)
				existingOnboarding.ModelName = strings.TrimSpace(req.ModelName)
				existingOnboarding.IsActive = true
				if err := tx.Save(&existingOnboarding).Error; err != nil {
					return err
				}
			} else {
				provider := model.AIProvider{
					ProviderType: req.ProviderType,
					Label:        "From Onboarding",
					APIKey:       apiKey,
					BaseURL:      strings.TrimSpace(req.BaseURL),
					ModelName:    strings.TrimSpace(req.ModelName),
					IsActive:     true,
				}
				if err := tx.Create(&provider).Error; err != nil {
					return err
				}
			}
		}

		if req.SyncImports {
			if err := tx.Where("1 = 1").Delete(&model.AgentCustomization{}).Error; err != nil {
				return err
			}
			for _, item := range req.ImportedItems {
				rec := model.AgentCustomization{
					Kind:     normalizeKind(item.Kind),
					Name:     strings.TrimSpace(item.Name),
					Filename: strings.TrimSpace(item.Filename),
					Content:  item.Content,
				}
				if rec.Name == "" {
					rec.Name = strings.TrimSuffix(filepath.Base(rec.Filename), filepath.Ext(rec.Filename))
				}
				if err := tx.Create(&rec).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return model.SetupStatusDTO{}, err
	}

	return s.GetStatus(ctx)
}

func (s *Service) resolveAPIKey(ctx context.Context, providerType, reqAPIKey string) string {
	if trimmed := strings.TrimSpace(reqAPIKey); trimmed != "" {
		return trimmed
	}
	var existing model.AIProvider
	if err := s.db.WithContext(ctx).Where("is_active = ? AND provider_type = ?", true, providerType).Order("id desc").First(&existing).Error; err == nil {
		return existing.APIKey
	}
	return ""
}

// CompleteSetup validates and persists onboarding configuration into the SQLite settings table and provider/customization tables.
func (s *Service) CompleteSetup(ctx context.Context, req model.CompleteSetupRequest) (model.SetupStatusDTO, error) {
	if strings.TrimSpace(req.ProviderType) == "" {
		return model.SetupStatusDTO{}, errors.New("provider_type is required")
	}
	req.APIKey = s.resolveAPIKey(ctx, req.ProviderType, req.APIKey)

	var passwordHash string
	if req.PasswordEnabled {
		if req.NewPassword == "" && req.ConfirmPassword == "" {
			if existingHash := s.settings.Get(ctx, settingPasswordHash, ""); existingHash != "" {
				passwordHash = existingHash
			}
		}
		if passwordHash == "" {
			if len(req.NewPassword) < 6 {
				return model.SetupStatusDTO{}, errors.New("password must be at least 6 characters")
			}
			if req.NewPassword != req.ConfirmPassword {
				return model.SetupStatusDTO{}, errors.New("new password and confirm password do not match")
			}
			hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
			if err != nil {
				return model.SetupStatusDTO{}, fmt.Errorf("hash password: %w", err)
			}
			passwordHash = string(hashed)
		}
	}

	modelName := strings.TrimSpace(req.ModelName)
	label := strings.TrimSpace(req.ProviderLabel)
	if label == "" {
		label = req.ProviderType
	}
	resolvedBaseURL := agent.ResolveBaseURL(req.ProviderType, req.BaseURL)
	summary := strings.TrimSpace(req.Summary)
	if summary == "" {
		summary = buildFallbackSummary(model.GenerateSummaryRequest{
			ProviderType:    req.ProviderType,
			ProviderLabel:   label,
			ModelName:       modelName,
			PersonaName:     req.PersonaName,
			PersonaPrompt:   req.PersonaPrompt,
			ImportedItems:   req.ImportedItems,
			PasswordEnabled: req.PasswordEnabled,
		}, modelName)
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AIProvider{}).Where("is_active = ?", true).Update("is_active", false).Error; err != nil {
			return err
		}

		providerTypeClean := strings.ToLower(strings.TrimSpace(req.ProviderType))
		var provider model.AIProvider
		if tx.Where("label = ? AND provider_type = ?", "From Onboarding", providerTypeClean).Order("id desc").First(&provider).Error == nil && provider.ID > 0 {
			if strings.TrimSpace(req.APIKey) != "" {
				provider.APIKey = strings.TrimSpace(req.APIKey)
			}
			provider.BaseURL = resolvedBaseURL
			provider.ModelName = modelName
			provider.IsActive = true
			if err := tx.Save(&provider).Error; err != nil {
				return err
			}
		} else {
			provider = model.AIProvider{
				ProviderType: providerTypeClean,
				Label:        "From Onboarding",
				APIKey:       strings.TrimSpace(req.APIKey),
				BaseURL:      resolvedBaseURL,
				ModelName:    modelName,
				IsActive:     true,
			}
			if err := tx.Create(&provider).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("1 = 1").Delete(&model.AgentCustomization{}).Error; err != nil {
			return err
		}
		for _, item := range req.ImportedItems {
			rec := model.AgentCustomization{
				Kind:     normalizeKind(item.Kind),
				Name:     strings.TrimSpace(item.Name),
				Filename: strings.TrimSpace(item.Filename),
				Content:  item.Content,
			}
			if rec.Name == "" {
				rec.Name = strings.TrimSuffix(filepath.Base(rec.Filename), filepath.Ext(rec.Filename))
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		}

		pwdFlag := "false"
		if req.PasswordEnabled {
			pwdFlag = "true"
		}

		langCode := strings.TrimSpace(req.Language)
		if langCode == "" {
			langCode = "en"
		}
		embedModelID := strings.TrimSpace(req.EmbeddingModelID)
		if embedModelID == "" && s.embedder != nil {
			embedModelID = s.embedder.ModelID()
		}
		embedDim := req.EmbeddingVectorDim
		if embedDim <= 0 && s.embedder != nil {
			embedDim = s.embedder.Dimensions()
		}

		pairs := map[string]string{
			settingOnboardingCompleted: "true",
			settingPasswordEnabled:     pwdFlag,
			settingPasswordHash:        passwordHash,
			settingPersonaName:         strings.TrimSpace(req.PersonaName),
			settingPersonaPrompt:       strings.TrimSpace(req.PersonaPrompt),
			settingDefaultLanguage:     langCode,
			settingOnboardingSummary:   summary,
			"orchestrator_provider_id":   strconv.FormatUint(uint64(provider.ID), 10),
			"orchestrator_provider_type": provider.ProviderType,
			"orchestrator_model_name":    modelName,
			"orchestrator_effort":        "low",
		}
		if embedModelID != "" {
			pairs[settingEmbeddingModelID] = embedModelID
		}
		if embedDim > 0 {
			pairs[settingEmbeddingVectorDim] = strconv.Itoa(embedDim)
		}
		for k, v := range pairs {
			setting := settingsModel.Setting{Key: k, Value: v}
			if err := tx.Save(&setting).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return model.SetupStatusDTO{}, err
	}

	return s.GetStatus(ctx)
}

// VerifyPassword checks the user-provided password against the stored bcrypt hash in settings.
func (s *Service) VerifyPassword(ctx context.Context, password string) (bool, error) {
	settingsMap, err := s.settings.GetAll(ctx)
	if err != nil {
		return false, err
	}
	if settingsMap[settingPasswordEnabled] != "true" || settingsMap[settingPasswordHash] == "" {
		return true, nil
	}
	if err := bcrypt.CompareHashAndPassword([]byte(settingsMap[settingPasswordHash]), []byte(password)); err != nil {
		return false, nil
	}
	return true, nil
}

// UpdateLanguage persists the active interface language code in SQLite settings.
func (s *Service) UpdateLanguage(ctx context.Context, langCode string) error {
	trimmed := strings.ToLower(strings.TrimSpace(langCode))
	if trimmed == "" {
		return errors.New("language is required")
	}
	return s.db.WithContext(ctx).Save(&settingsModel.Setting{
		Key:   settingDefaultLanguage,
		Value: trimmed,
	}).Error
}

func normalizeKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "skill", "workflow", "rule":
		return strings.ToLower(strings.TrimSpace(kind))
	default:
		return "rule"
	}
}

// GeneratePersonaName uses the configured AI provider to generate a persona name, passing persona_prompt as context.
func (s *Service) GeneratePersonaName(ctx context.Context, req model.PersonaAIRequest) (model.PersonaAIResponse, error) {
	apiKey := s.resolveAPIKey(ctx, req.ProviderType, req.APIKey)
	llmCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: req.ProviderType,
		APIKey:       apiKey,
		BaseURL:      req.BaseURL,
		ModelName:    req.ModelName,
	})
	if err != nil {
		return model.PersonaAIResponse{}, err
	}

	langName := resolveSummaryLanguageName(req.Language)
	draftPrompt := strings.TrimSpace(req.PersonaPrompt)
	if draftPrompt == "" {
		draftPrompt = "(empty — invent a completely fresh, original name)"
	}

	styles := []string{
		"a natural human first name (e.g., Aria, Raka, Nadine, Kairo, Sora, Tari, Mika, Julian)",
		"a distinctive, warm human-like name or nickname (1–2 words)",
		"a crisp, memorable character or literary name (1–2 words)",
		"a grounded, evocative nature-inspired or mythological given name (1–2 words)",
	}
	chosenStyle := styles[rand.IntN(len(styles))]

	avoidClause := ""
	if prev := strings.TrimSpace(req.PersonaName); prev != "" {
		avoidClause = fmt.Sprintf("- Do NOT reuse or closely resemble the current name %q.\n", prev)
	}

	prompt := fmt.Sprintf(
		"Invent ONE original, memorable name for an AI agent (1 to 2 words max) in %s, using %s.\n"+
			"Use the following system prompt as context for personality/vibe (if empty, pick any fitting name):\n%s\n\n"+
			"Rules:\n"+
			"- Prefer natural human names or distinct character names.\n"+
			"- NEVER use cliché words like \"Cerdas\", \"Pintar\", \"Smart\", \"Genius\", \"AI\", \"Assistant\", \"Asisten\", \"Bot\", or \"Helper\".\n"+
			"%s"+
			"- Reply ONLY with the name itself — no quotes, no markdown, no punctuation, no explanation.",
		langName, chosenStyle, draftPrompt, avoidClause,
	)

	reply, err := generatePromptWithRetry(
		llmCtx,
		llm,
		prompt,
		fastCallOptions(512, llms.WithTemperature(0.85)),
		[]llms.CallOption{llms.WithMaxTokens(1024), llms.WithTemperature(0.85)},
	)
	if err != nil {
		return model.PersonaAIResponse{}, err
	}

	firstLine := strings.Split(reply, "\n")[0]
	name := strings.Trim(strings.TrimSpace(firstLine), "\"'`*")
	if name == "" {
		return model.PersonaAIResponse{}, errors.New("model returned an empty agent name")
	}
	return model.PersonaAIResponse{Name: name}, nil
}

// ImprovePersonaPrompt refines and structures a draft system prompt (>= 50 non-space characters) in the selected language.
func (s *Service) ImprovePersonaPrompt(ctx context.Context, req model.PersonaAIRequest) (model.PersonaAIResponse, error) {
	if countNonSpaceRunes(req.PersonaPrompt) < 50 {
		return model.PersonaAIResponse{}, errors.New("system prompt must be at least 50 non-space characters")
	}

	apiKey := s.resolveAPIKey(ctx, req.ProviderType, req.APIKey)
	llmCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: req.ProviderType,
		APIKey:       apiKey,
		BaseURL:      req.BaseURL,
		ModelName:    req.ModelName,
	})
	if err != nil {
		return model.PersonaAIResponse{}, err
	}

	langName := resolveSummaryLanguageName(req.Language)
	personaName := strings.TrimSpace(req.PersonaName)
	if personaName == "" {
		personaName = "Kancil Assistant"
	}

	prompt := fmt.Sprintf(
		"You are an expert prompt engineer. Rewrite and improve the following AI system prompt in %s so it is clear, structured, actionable, and concise (around 150-300 words, using short bullet points without filler, preserving the user's intent, agent name %q, role, tone, constraints, and response guidelines).\n\n"+
			"Draft system prompt:\n%s\n\n"+
			"Reply ONLY with the improved system prompt text in %s, without meta-commentary or wrapping quotes.",
		langName, personaName, strings.TrimSpace(req.PersonaPrompt), langName,
	)

	improved, err := generatePromptWithRetry(
		llmCtx,
		llm,
		prompt,
		fastCallOptions(1024),
		[]llms.CallOption{llms.WithMaxTokens(2048)},
	)
	if err != nil {
		return model.PersonaAIResponse{}, err
	}

	if improved == "" {
		return model.PersonaAIResponse{}, errors.New("model returned an empty system prompt")
	}
	return model.PersonaAIResponse{Prompt: improved}, nil
}

func stripThinkingTags(s string) string {
	for {
		start := strings.Index(s, "<think>")
		if start == -1 {
			break
		}
		end := strings.Index(s[start:], "</think>")
		if end == -1 {
			s = s[:start]
			break
		}
		s = s[:start] + s[start+end+len("</think>"):]
	}
	return strings.TrimSpace(s)
}

func fastCallOptions(maxTokens int, extra ...llms.CallOption) []llms.CallOption {
	opts := []llms.CallOption{
		llms.WithThinkingEffort(llms.ThinkingEffortLow),
		llms.WithReturnThinking(false),
		llms.WithMaxTokens(maxTokens),
	}
	return append(opts, extra...)
}

func generatePromptWithRetry(
	ctx context.Context,
	llm llms.Model,
	prompt string,
	primaryOpts []llms.CallOption,
	fallbackOpts []llms.CallOption,
) (string, error) {
	reply, err := llms.GenerateFromSinglePrompt(ctx, llm, prompt, primaryOpts...)
	if err == nil {
		if cleaned := stripThinkingTags(reply); cleaned != "" {
			return cleaned, nil
		}
	}
	if ctx.Err() != nil {
		if err != nil {
			return "", err
		}
		return "", ctx.Err()
	}

	retryReply, retryErr := llms.GenerateFromSinglePrompt(ctx, llm, prompt, fallbackOpts...)
	if retryErr != nil {
		if err != nil {
			return "", err
		}
		return "", retryErr
	}
	return stripThinkingTags(retryReply), nil
}

func countNonSpaceRunes(s string) int {
	n := 0
	for _, r := range s {
		if !unicode.IsSpace(r) {
			n++
		}
	}
	return n
}

func buildSummaryPrompt(req model.GenerateSummaryRequest, modelName string) string {
	providerLabel := req.ProviderLabel
	if providerLabel == "" {
		providerLabel = req.ProviderType
	}
	persona := strings.TrimSpace(req.PersonaName)
	if persona == "" {
		persona = "Default Kancil Assistant"
	}
	personaPrompt := strings.TrimSpace(req.PersonaPrompt)
	if personaPrompt == "" {
		personaPrompt = "Default helpful assistant instructions"
	} else if len(personaPrompt) > 400 {
		personaPrompt = personaPrompt[:400] + "..."
	}
	access := "Open access (no password)"
	if req.PasswordEnabled {
		access = "Password protected"
	}
	embedInfo := strings.TrimSpace(req.EmbeddingModelID)
	if embedInfo == "" {
		embedInfo = "Default offline model"
	}
	if req.EmbeddingVectorDim > 0 {
		embedInfo = fmt.Sprintf("%s (%d-dim SQLite vector)", embedInfo, req.EmbeddingVectorDim)
	}

	importNames := make([]string, 0, len(req.ImportedItems))
	for _, it := range req.ImportedItems {
		importNames = append(importNames, fmt.Sprintf("%s (%s)", it.Name, it.Kind))
	}
	importsLine := "None"
	if len(importNames) > 0 {
		importsLine = strings.Join(importNames, ", ")
	}

	langName := resolveSummaryLanguageName(req.Language)

	return fmt.Sprintf(
		"You are Kancil AI. Write a concise, complete onboarding summary in %s using ONLY the exact 5-section + Launch Readiness structure below.\n"+
			"Strict rules:\n"+
			"- Translate the section titles naturally into %s.\n"+
			"- Keep the ENTIRE output strictly under 120 words (1 short sentence, max ~18 words per line).\n"+
			"- Plain text only (no markdown headings, bolding, or code fences).\n"+
			"- Every line MUST end as a complete sentence; never stop mid-sentence.\n\n"+
			"1. Language & AI Provider: <1 short sentence: language, provider, model>\n"+
			"2. Offline Embedding & Vector DB: <1 short sentence: embedding model and vector dimensions>\n"+
			"3. Agent Identity & System Prompt Review: <1 short sentence: agent name and concise tone/clarity review>\n"+
			"4. Skills & Rules: <1 short sentence: imported skills/rules names or none>\n"+
			"5. Access Security: <1 short sentence: password-protected or open access>\n"+
			"Launch Readiness: <1 short complete closing sentence>\n\n"+
			"Configuration data:\n"+
			"- Default Language: %s\n"+
			"- AI Provider: %s (model: %s)\n"+
			"- Offline Embedding Model: %s\n"+
			"- Agent Name: %s\n"+
			"- System Prompt Excerpt: %s\n"+
			"- Imported Skills/Workflows/Rules: %s\n"+
			"- Access Security: %s\n\n"+
			"Respond ONLY in %s.",
		langName, langName, langName, providerLabel, modelName, embedInfo, persona, personaPrompt, importsLine, access, langName,
	)
}

func resolveSummaryLanguageName(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "id":
		return "Indonesian"
	case "zh":
		return "Chinese (Simplified)"
	case "ja":
		return "Japanese"
	case "ar":
		return "Arabic"
	case "ru":
		return "Russian"
	default:
		return "English"
	}
}

func buildFallbackSummary(req model.GenerateSummaryRequest, modelName string) string {
	providerLabel := req.ProviderLabel
	if providerLabel == "" {
		providerLabel = req.ProviderType
	}
	persona := strings.TrimSpace(req.PersonaName)
	if persona == "" {
		persona = "Default Kancil Assistant"
	}
	access := "open access (no password)"
	if req.PasswordEnabled {
		access = "password-protected access"
	}
	importDesc := "None"
	if len(req.ImportedItems) > 0 {
		names := make([]string, 0, len(req.ImportedItems))
		for _, it := range req.ImportedItems {
			names = append(names, fmt.Sprintf("%s (%s)", it.Name, it.Kind))
		}
		importDesc = strings.Join(names, ", ")
	}
	embedDesc := strings.TrimSpace(req.EmbeddingModelID)
	if embedDesc == "" {
		embedDesc = "Default offline model"
	}
	if req.EmbeddingVectorDim > 0 {
		embedDesc = fmt.Sprintf("%s (%d-dim)", embedDesc, req.EmbeddingVectorDim)
	}

	return fmt.Sprintf(
		"1. Language & AI Provider: %s (%s)\n"+
			"2. Offline Embedding & Vector DB: %s\n"+
			"3. Agent Identity & System Prompt Review: %s\n"+
			"4. Skills & Rules: %s\n"+
			"5. Access Security: %s\n"+
			"Launch Readiness: Ready for tool orchestration.",
		providerLabel, modelName, embedDesc, persona, importDesc, access,
	)
}
