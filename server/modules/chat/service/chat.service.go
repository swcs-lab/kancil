package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"

	"kancil/server/core/agent"
	"kancil/server/modules/chat/model"
	settingsModel "kancil/server/modules/settings/model"
	setupModel "kancil/server/modules/setup/model"
)

// Service manages chat sessions, messages, and LLM-powered title generation in master.db.
type Service struct {
	db *gorm.DB
}

// New creates a chat Service.
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// ListSessions returns registered sessions for a given project_path ("" for no-project sessions).
func (s *Service) ListSessions(ctx context.Context, projectPath string) ([]model.ChatSession, error) {
	clean := strings.TrimSpace(projectPath)
	var rows []model.ChatSession
	if err := s.db.WithContext(ctx).
		Where("project_path = ?", clean).
		Order("updated_at desc, created_at desc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// CreateSession registers a new chat session in master.db.
func (s *Service) CreateSession(ctx context.Context, req model.CreateSessionRequest) (model.ChatSession, error) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		id = fmt.Sprintf("chat-%d", time.Now().UnixNano())
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "New Chat"
	}
	session := model.ChatSession{
		ID:          id,
		Title:       title,
		ProjectPath: strings.TrimSpace(req.ProjectPath),
	}
	if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
		return model.ChatSession{}, err
	}
	return session, nil
}

// ListMessages returns ordered messages for a session.
func (s *Service) ListMessages(ctx context.Context, sessionID string) ([]model.ChatMessage, error) {
	var rows []model.ChatMessage
	if err := s.db.WithContext(ctx).
		Where("session_id = ?", strings.TrimSpace(sessionID)).
		Order("id asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// SendMessage persists the user message, calls the active LLM provider, and persists the assistant reply.
func (s *Service) SendMessage(ctx context.Context, sessionID string, req model.SendMessageRequest) (model.SendMessageResponse, error) {
	sid := strings.TrimSpace(sessionID)
	content := strings.TrimSpace(req.Content)
	if sid == "" || content == "" {
		return model.SendMessageResponse{}, errors.New("session_id and content are required")
	}

	var session model.ChatSession
	if err := s.db.WithContext(ctx).First(&session, "id = ?", sid).Error; err != nil {
		return model.SendMessageResponse{}, err
	}

	userMsg := model.ChatMessage{
		SessionID: sid,
		Role:      "user",
		Content:   content,
	}
	if err := s.db.WithContext(ctx).Create(&userMsg).Error; err != nil {
		return model.SendMessageResponse{}, err
	}

	history, _ := s.ListMessages(ctx, sid)
	replyText := s.generateAssistantReply(ctx, session.ProjectPath, history)

	assistantMsg := model.ChatMessage{
		SessionID: sid,
		Role:      "assistant",
		Content:   replyText,
	}
	if err := s.db.WithContext(ctx).Create(&assistantMsg).Error; err != nil {
		return model.SendMessageResponse{}, err
	}

	_ = s.db.WithContext(ctx).Model(&session).Update("updated_at", time.Now()).Error

	return model.SendMessageResponse{
		UserMessage:      userMsg,
		AssistantMessage: assistantMsg,
	}, nil
}

// GenerateTitle creates a concise 3-6 word title from the first user prompt and saves it to the session.
func (s *Service) GenerateTitle(ctx context.Context, sessionID string, req model.GenerateTitleRequest) (string, error) {
	sid := strings.TrimSpace(sessionID)
	prompt := strings.TrimSpace(req.Prompt)
	if sid == "" || prompt == "" {
		return "", errors.New("session_id and prompt are required")
	}

	fallback := fallbackTitleFromPrompt(prompt)
	title := fallback

	var provider setupModel.AIProvider
	if err := s.db.WithContext(ctx).Where("is_active = ?", true).First(&provider).Error; err == nil {
		llmCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()

		if llm, lErr := agent.NewLLM(llmCtx, agent.ProviderConfig{
			ProviderType: provider.ProviderType,
			APIKey:       provider.APIKey,
			BaseURL:      provider.BaseURL,
			ModelName:    provider.ModelName,
		}); lErr == nil {
			langHint := strings.TrimSpace(req.Language)
			if langHint == "" {
				langHint = "same language as the user prompt"
			}
			instruction := fmt.Sprintf(
				"Summarize the following user prompt into a concise chat tab title (3 to 6 words, no quotes, no trailing period, in %s):\n\n%s",
				langHint,
				prompt,
			)
			if resp, gErr := llms.GenerateFromSinglePrompt(
				llmCtx,
				llm,
				instruction,
				llms.WithMaxTokens(32),
				llms.WithTemperature(0.2),
			); gErr == nil {
				cleaned := cleanGeneratedTitle(resp)
				if cleaned != "" {
					title = cleaned
				}
			}
		}
	}

	_ = s.db.WithContext(ctx).
		Model(&model.ChatSession{}).
		Where("id = ?", sid).
		Update("title", title).Error

	return title, nil
}

// DeleteSession removes a chat session and all its messages.
func (s *Service) DeleteSession(ctx context.Context, sessionID string) error {
	sid := strings.TrimSpace(sessionID)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("session_id = ?", sid).Delete(&model.ChatMessage{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.ChatSession{}, "id = ?", sid).Error
	})
}

func (s *Service) generateAssistantReply(ctx context.Context, projectPath string, history []model.ChatMessage) string {
	var provider setupModel.AIProvider
	if err := s.db.WithContext(ctx).Where("is_active = ?", true).First(&provider).Error; err != nil {
		return "No active AI provider configured yet. Please configure one in Providers."
	}

	llmCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: provider.ProviderType,
		APIKey:       provider.APIKey,
		BaseURL:      provider.BaseURL,
		ModelName:    provider.ModelName,
	})
	if err != nil {
		return fmt.Sprintf("Failed to initialize AI provider: %v", err)
	}

	var sysSetting settingsModel.Setting
	sysPrompt := "You are Kancil AI, a concise and helpful engineering assistant."
	if err := s.db.WithContext(ctx).First(&sysSetting, "key = ?", "persona_prompt").Error; err == nil && strings.TrimSpace(sysSetting.Value) != "" {
		sysPrompt = strings.TrimSpace(sysSetting.Value)
	}
	if projectPath != "" {
		sysPrompt += fmt.Sprintf("\nActive project folder: %s", projectPath)
	}

	msgs := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, sysPrompt),
	}
	for _, m := range history {
		role := llms.ChatMessageTypeHuman
		if m.Role == "assistant" {
			role = llms.ChatMessageTypeAI
		}
		msgs = append(msgs, llms.TextParts(role, m.Content))
	}

	resp, err := llm.GenerateContent(llmCtx, msgs)
	if err != nil || len(resp.Choices) == 0 {
		if err != nil {
			return fmt.Sprintf("Provider error: %v", err)
		}
		return "Empty response from provider."
	}
	return strings.TrimSpace(resp.Choices[0].Content)
}

func fallbackTitleFromPrompt(prompt string) string {
	fields := strings.Fields(strings.TrimSpace(prompt))
	if len(fields) == 0 {
		return "New Chat"
	}
	if len(fields) > 5 {
		fields = fields[:5]
	}
	joined := strings.Join(fields, " ")
	if len(joined) > 42 {
		return strings.TrimSpace(joined[:42]) + "..."
	}
	return joined
}

func cleanGeneratedTitle(raw string) string {
	line := strings.Split(strings.TrimSpace(raw), "\n")[0]
	line = strings.Trim(line, "\"'`*#.:- ")
	if len(line) > 50 {
		line = strings.TrimSpace(line[:50]) + "..."
	}
	return line
}
