package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"

	"kancil/server/core/agent"
	"kancil/server/core/tools"
	"kancil/server/modules/chat/model"
	settingsModel "kancil/server/modules/settings/model"
	setupModel "kancil/server/modules/setup/model"
)

// StreamEventFunc receives live streaming events during an assistant turn.
type StreamEventFunc func(kind, title, content string)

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
	return s.SendMessageStream(ctx, sessionID, req, nil)
}

// SendMessageStream persists the user message, streams reasoning/thinking/text deltas, and saves trace_json.
func (s *Service) SendMessageStream(ctx context.Context, sessionID string, req model.SendMessageRequest, onEvent StreamEventFunc) (model.SendMessageResponse, error) {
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
	replyText, tracePayload := s.generateAssistantTurn(ctx, session.ProjectPath, req.Language, history, onEvent)

	traceBytes, _ := json.Marshal(tracePayload)
	assistantMsg := model.ChatMessage{
		SessionID: sid,
		Role:      "assistant",
		Content:   replyText,
		TraceJSON: string(traceBytes),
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

func (s *Service) generateAssistantTurn(ctx context.Context, projectPath, reqLang string, history []model.ChatMessage, onEvent StreamEventFunc) (string, model.ChatTracePayload) {
	started := time.Now()
	trace := model.ChatTracePayload{
		ThinkingSteps: []string{},
		ToolCalls:     []model.ChatToolRecord{},
	}

	var provider setupModel.AIProvider
	if err := s.db.WithContext(ctx).Where("is_active = ?", true).First(&provider).Error; err != nil {
		trace.DurationMs = time.Since(started).Milliseconds()
		return "No active AI provider configured yet. Please configure one in Providers.", trace
	}
	trace.Provider = provider.ProviderType
	trace.Model = provider.ModelName

	llmCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: provider.ProviderType,
		APIKey:       provider.APIKey,
		BaseURL:      provider.BaseURL,
		ModelName:    provider.ModelName,
	})
	if err != nil {
		trace.DurationMs = time.Since(started).Milliseconds()
		return fmt.Sprintf("Failed to initialize AI provider: %v", err), trace
	}

	var sysSetting settingsModel.Setting
	sysPrompt := "You are Kancil AI, a concise and helpful engineering assistant."
	if err := s.db.WithContext(ctx).First(&sysSetting, "key = ?", "persona_prompt").Error; err == nil && strings.TrimSpace(sysSetting.Value) != "" {
		sysPrompt = strings.TrimSpace(sysSetting.Value)
	}

	activeLang := strings.TrimSpace(reqLang)
	if activeLang == "" {
		var langSetting settingsModel.Setting
		if err := s.db.WithContext(ctx).First(&langSetting, "key = ?", "default_language").Error; err == nil {
			activeLang = strings.TrimSpace(langSetting.Value)
		}
	}
	if activeLang != "" {
		sysPrompt += fmt.Sprintf("\n\nDefault response language: %s. Always respond in this language unless the user explicitly asks to switch languages during the conversation.", languageDisplayName(activeLang))
	}

	var llmTools []llms.Tool
	var toolExecutors map[string]tools.WorkspaceToolExecutor
	if strings.TrimSpace(projectPath) != "" {
		sysPrompt += fmt.Sprintf("\nActive project folder: %s. You have workspace file & folder tools (list_files, read_file, write_file, edit_file, delete_path, rename_or_move, create_folder, search_files) sandboxed to this project. Use them directly when asked about project files.", projectPath)
		llmTools, toolExecutors = tools.BuildWorkspaceTools(projectPath)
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

	var reasoningBuf strings.Builder
	var thinkingBuf strings.Builder
	var finalContent strings.Builder

	const maxToolRounds = 8
	for round := range maxToolRounds {
		var inThinkTag bool
		var tagCarry string
		var roundText strings.Builder

		callOpts := []llms.CallOption{}
		if len(llmTools) > 0 {
			callOpts = append(callOpts, llms.WithTools(llmTools))
		}
		callOpts = append(callOpts,
			llms.WithStreamingReasoningFunc(func(_ context.Context, reasoningChunk, _ []byte) error {
				if len(reasoningChunk) > 0 {
					chunkStr := string(reasoningChunk)
					reasoningBuf.WriteString(chunkStr)
					if onEvent != nil {
						onEvent("reasoning_delta", "Reasoning", chunkStr)
					}
				}
				return nil
			}),
			llms.WithStreamingFunc(func(_ context.Context, chunk []byte) error {
				if len(chunk) == 0 || isToolCallStreamChunk(chunk) {
					return nil
				}
				str := tagCarry + string(chunk)
				tagCarry = ""
				for str != "" {
					if inThinkTag {
						if idx := strings.Index(str, "</think>"); idx >= 0 {
							if idx > 0 {
								part := str[:idx]
								thinkingBuf.WriteString(part)
								if onEvent != nil {
									onEvent("thinking_delta", "Thinking", part)
								}
							}
							inThinkTag = false
							str = str[idx+len("</think>"):]
							continue
						}
						if strings.HasSuffix(str, "<") || strings.HasSuffix(str, "</") || strings.HasSuffix(str, "</think") {
							if cut := strings.LastIndex(str, "<"); cut > 0 {
								part := str[:cut]
								thinkingBuf.WriteString(part)
								if onEvent != nil {
									onEvent("thinking_delta", "Thinking", part)
								}
								tagCarry = str[cut:]
							} else {
								tagCarry = str
							}
							break
						}
						thinkingBuf.WriteString(str)
						if onEvent != nil {
							onEvent("thinking_delta", "Thinking", str)
						}
						break
					}
					if idx := strings.Index(str, "<think>"); idx >= 0 {
						if idx > 0 {
							roundText.WriteString(str[:idx])
							if onEvent != nil {
								onEvent("text_delta", "", str[:idx])
							}
						}
						inThinkTag = true
						str = str[idx+len("<think>"):]
						continue
					}
					if strings.HasSuffix(str, "<") || strings.HasSuffix(str, "<think") {
						if cut := strings.LastIndex(str, "<"); cut > 0 {
							roundText.WriteString(str[:cut])
							if onEvent != nil {
								onEvent("text_delta", "", str[:cut])
							}
							tagCarry = str[cut:]
						} else {
							tagCarry = str
						}
						break
					}
					roundText.WriteString(str)
					if onEvent != nil {
						onEvent("text_delta", "", str)
					}
					break
				}
				return nil
			}),
		)

		resp, genErr := llm.GenerateContent(llmCtx, msgs, callOpts...)
		if genErr != nil || len(resp.Choices) == 0 {
			trace.DurationMs = time.Since(started).Milliseconds()
			if genErr != nil {
				return fmt.Sprintf("Provider error: %v", genErr), trace
			}
			return "Empty response from provider.", trace
		}

		choice := resp.Choices[0]
		extractUsageIntoTrace(choice.GenerationInfo, &trace)

		cleanContent, extractedThink := extractThinkBlocks(choice.Content)
		for _, th := range extractedThink {
			trace.ThinkingChars += len(th)
			trace.ThinkingSteps = append(trace.ThinkingSteps, th)
		}

		if len(choice.ToolCalls) == 0 || round == maxToolRounds-1 {
			finalContent.WriteString(cleanContent)
			break
		}

		aiMsg := llms.MessageContent{Role: llms.ChatMessageTypeAI}
		for _, tc := range choice.ToolCalls {
			aiMsg.Parts = append(aiMsg.Parts, tc)
		}
		msgs = append(msgs, aiMsg)

		for _, tc := range choice.ToolCalls {
			toolName := ""
			toolArgs := ""
			if tc.FunctionCall != nil {
				toolName = tc.FunctionCall.Name
				toolArgs = tc.FunctionCall.Arguments
			}
			if onEvent != nil {
				onEvent("tool_call", toolName, toolArgs)
			}
			var out string
			status := "completed"
			if execFn, ok := toolExecutors[toolName]; ok {
				res, execErr := execFn(llmCtx, toolArgs)
				if execErr != nil {
					status = "error"
					out = fmt.Sprintf("Error: %v", execErr)
				} else {
					out = res
				}
			} else {
				status = "error"
				out = fmt.Sprintf("Unknown tool: %s", toolName)
			}
			if onEvent != nil {
				onEvent("tool_result", toolName, out)
			}
			trace.ToolCalls = append(trace.ToolCalls, model.ChatToolRecord{
				ID:     tc.ID,
				Name:   toolName,
				Input:  toolArgs,
				Output: out,
				Status: status,
			})
			msgs = append(msgs, llms.MessageContent{
				Role: llms.ChatMessageTypeTool,
				Parts: []llms.ContentPart{
					llms.ToolCallResponse{
						ToolCallID: tc.ID,
						Name:       toolName,
						Content:    out,
					},
				},
			})
		}
	}

	trace.DurationMs = time.Since(started).Milliseconds()
	if rText := strings.TrimSpace(reasoningBuf.String()); rText != "" {
		trace.ReasoningChars = len(rText)
		trace.ThinkingSteps = append(trace.ThinkingSteps, rText)
	}
	if trace.ThinkingChars == 0 && thinkingBuf.Len() > 0 {
		trimmed := strings.TrimSpace(thinkingBuf.String())
		if trimmed != "" {
			trace.ThinkingChars = len(trimmed)
			trace.ThinkingSteps = append(trace.ThinkingSteps, trimmed)
		}
	}

	trace.ToolCallsCount = len(trace.ToolCalls)
	replyStr := strings.TrimSpace(finalContent.String())
	if trace.PromptTokens == 0 {
		var totalChars int
		for _, m := range history {
			totalChars += len(m.Content)
		}
		trace.PromptTokens = (len(sysPrompt) + totalChars) / 4
	}
	if trace.CompletionTokens == 0 {
		trace.CompletionTokens = len(replyStr) / 4
	}

	return replyStr, trace
}

func languageDisplayName(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "id":
		return "Indonesian (id)"
	case "ar":
		return "Arabic (ar)"
	case "ja":
		return "Japanese (ja)"
	case "ru":
		return "Russian (ru)"
	case "zh":
		return "Chinese (zh)"
	default:
		return "English (en)"
	}
}

func isToolCallStreamChunk(chunk []byte) bool {
	trimmed := strings.TrimSpace(string(chunk))
	if !strings.HasPrefix(trimmed, "[") || !strings.HasSuffix(trimmed, "]") {
		return false
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(trimmed), &arr); err != nil || len(arr) == 0 {
		return false
	}
	_, hasType := arr[0]["type"]
	_, hasFunc := arr[0]["function"]
	return hasType && hasFunc
}

func extractThinkBlocks(raw string) (string, []string) {
	var steps []string
	out := raw
	for {
		start := strings.Index(out, "<think>")
		if start == -1 {
			break
		}
		end := strings.Index(out[start:], "</think>")
		if end == -1 {
			break
		}
		inner := strings.TrimSpace(out[start+len("<think>") : start+end])
		if inner != "" {
			steps = append(steps, inner)
		}
		out = out[:start] + out[start+end+len("</think>"):]
	}
	return strings.TrimSpace(out), steps
}

func extractUsageIntoTrace(info map[string]any, trace *model.ChatTracePayload) {
	if len(info) == 0 {
		return
	}
	trace.PromptTokens = firstPositiveInt(info, "PromptTokens", "prompt_tokens", "InputTokens", "input_tokens")
	trace.CompletionTokens = firstPositiveInt(info, "CompletionTokens", "completion_tokens", "OutputTokens", "output_tokens")
	trace.CachedTokens = firstPositiveInt(info, "CachedTokens", "cached_tokens", "CacheReadInputTokens", "cache_read_input_tokens")
}

func firstPositiveInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if raw, ok := m[k]; ok {
			switch v := raw.(type) {
			case int:
				if v > 0 {
					return v
				}
			case int64:
				if v > 0 {
					return int(v)
				}
			case float64:
				if v > 0 {
					return int(v)
				}
			}
		}
	}
	return 0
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
