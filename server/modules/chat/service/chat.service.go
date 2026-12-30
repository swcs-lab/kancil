package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"

	"kancil/server/core/agent"
	"kancil/server/core/embedding"
	"kancil/server/core/tools"
	"kancil/server/core/vector"
	"kancil/server/modules/chat/model"
	modelsModel "kancil/server/modules/models/model"
	settingsModel "kancil/server/modules/settings/model"
	setupModel "kancil/server/modules/setup/model"
)

// StreamEventFunc receives live streaming events during an assistant turn.
type StreamEventFunc func(kind, title, content string)

type approvalManager struct {
	mu      sync.Mutex
	pending map[string]chan bool
}

func newApprovalManager() *approvalManager {
	return &approvalManager{pending: make(map[string]chan bool)}
}

func (m *approvalManager) register(id string) chan bool {
	ch := make(chan bool, 1)
	m.mu.Lock()
	m.pending[id] = ch
	m.mu.Unlock()
	return ch
}

func (m *approvalManager) unregister(id string) {
	m.mu.Lock()
	delete(m.pending, id)
	m.mu.Unlock()
}

func (m *approvalManager) resolve(id string, approved bool) bool {
	m.mu.Lock()
	ch, ok := m.pending[id]
	if ok {
		delete(m.pending, id)
	}
	m.mu.Unlock()
	if ok {
		select {
		case ch <- approved:
		default:
		}
	}
	return ok
}

// Service manages chat sessions, messages, vector history in session.db, and LLM-powered title generation.
type Service struct {
	db         *gorm.DB
	embedder   embedding.Embedder
	sessionVec *vector.SQLiteVectorStore
	approvals  *approvalManager
}

// New creates a chat Service.
func New(db *gorm.DB) *Service {
	return &Service{
		db:        db,
		approvals: newApprovalManager(),
	}
}

// NewWithDependencies creates a chat Service wired with embedding and session.db vector history storage.
func NewWithDependencies(db *gorm.DB, embedder embedding.Embedder, sessionVec *vector.SQLiteVectorStore) *Service {
	return &Service{
		db:         db,
		embedder:   embedder,
		sessionVec: sessionVec,
		approvals:  newApprovalManager(),
	}
}

// ResolveToolApproval delivers the user's Approve/Deny choice to a blocked tool call.
func (s *Service) ResolveToolApproval(approvalID string, approved bool) bool {
	if s.approvals == nil {
		return false
	}
	return s.approvals.resolve(strings.TrimSpace(approvalID), approved)
}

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

func (s *Service) resolveProjectPath(ctx context.Context, projectID *string) string {
	if s.db == nil || projectID == nil {
		return ""
	}
	pid := strings.TrimSpace(*projectID)
	if pid == "" {
		return ""
	}
	var path string
	_ = s.db.WithContext(ctx).
		Table("projects").
		Select("path").
		Where("id = ?", pid).
		Limit(1).
		Scan(&path).Error
	return strings.TrimSpace(path)
}

// ListSessions returns registered sessions for a given project_id ("" for no-project sessions).
func (s *Service) ListSessions(ctx context.Context, projectID string) ([]model.ChatSession, error) {
	clean := strings.TrimSpace(projectID)
	var rows []model.ChatSession
	q := s.db.WithContext(ctx)
	if clean == "" {
		q = q.Where("project_id IS NULL")
	} else {
		q = q.Where("project_id = ?", clean)
	}
	if err := q.Order("updated_at desc, created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// CreateSession registers a new chat session in master.db with a UUIDv7 ID.
func (s *Service) CreateSession(ctx context.Context, req model.CreateSessionRequest) (model.ChatSession, error) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		if u, err := uuid.NewV7(); err == nil {
			id = u.String()
		} else {
			id = uuid.NewString()
		}
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "New Chat"
	}
	session := model.ChatSession{
		ID:        id,
		Title:     title,
		ProjectID: normalizeProjectIDPtr(req.ProjectID),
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

// ListMessagesPaginated returns up to limit messages before beforeID (or the latest limit messages if beforeID <= 0), ordered ascending by id.
func (s *Service) ListMessagesPaginated(ctx context.Context, sessionID string, limit, beforeID int) ([]model.ChatMessage, bool, error) {
	if limit <= 0 {
		limit = 30
	}
	q := s.db.WithContext(ctx).Where("session_id = ?", strings.TrimSpace(sessionID))
	if beforeID > 0 {
		q = q.Where("id < ?", beforeID)
	}
	var descRows []model.ChatMessage
	if err := q.Order("id desc").Limit(limit + 1).Find(&descRows).Error; err != nil {
		return nil, false, err
	}
	hasMore := len(descRows) > limit
	if hasMore {
		descRows = descRows[:limit]
	}
	// Reverse to ascending order
	for i, j := 0, len(descRows)-1; i < j; i, j = i+1, j-1 {
		descRows[i], descRows[j] = descRows[j], descRows[i]
	}
	return descRows, hasMore, nil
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

	sessionLang := s.resolveAndPersistSessionLanguage(ctx, &session, req.Language, content)
	cmd := detectSlashCommand(req.Command, content)
	skillContext := s.loadMentionedSkillsContext(ctx, content)

	history, _ := s.ListMessages(ctx, sid)
	historyWithRecall := s.buildHistoryWithVectorRecall(ctx, sid, content, history)
	projectPath := s.resolveProjectPath(ctx, session.ProjectID)
	replyText, tracePayload := s.generateAssistantTurn(ctx, projectPath, sessionLang, req.ExecutionMode, cmd, skillContext, historyWithRecall, onEvent)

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

	if cmd == "plan" || cmd == "review" {
		art := s.saveArtifact(ctx, sid, session.ProjectID, cmd, replyText)
		if art != nil && onEvent != nil {
			if rawArt, err := json.Marshal(art); err == nil {
				onEvent("artifact_created", art.ID, string(rawArt))
			}
		}
	}

	_ = s.db.WithContext(ctx).Model(&session).Update("updated_at", time.Now()).Error
	s.indexTurnToSessionVector(ctx, sid, assistantMsg.ID, content, replyText)

	return model.SendMessageResponse{
		UserMessage:      userMsg,
		AssistantMessage: assistantMsg,
	}, nil
}

var skillMentionRegex = regexp.MustCompile(`:skill/([a-zA-Z0-9._-]+)`)

func detectSlashCommand(explicit, content string) string {
	c := strings.ToLower(strings.TrimSpace(explicit))
	if c == "brainstrom" {
		c = "brainstorm"
	}
	if c == "plan" || c == "review" || c == "brainstorm" {
		return c
	}
	trimmed := strings.ToLower(strings.TrimSpace(content))
	switch {
	case strings.HasPrefix(trimmed, "/plan"):
		return "plan"
	case strings.HasPrefix(trimmed, "/review"):
		return "review"
	case strings.HasPrefix(trimmed, "/brainstorm"), strings.HasPrefix(trimmed, "/brainstrom"):
		return "brainstorm"
	default:
		return ""
	}
}

func buildSlashCommandInstruction(command string) string {
	switch command {
	case "plan":
		return `SLASH COMMAND /plan ACTIVE:
Inspect the project codebase first (read-only), then output a structured Markdown Implementation Plan with these exact sections:
# Implementation Plan — <Concise Title>
## Goal Description
## Proposed Changes (grouped by component using [NEW], [MODIFY], [DELETE] and file paths; include Mermaid flowchart/sequence diagrams where helpful)
## Verification Plan (Automated Tests & Manual Verification)
Do NOT edit any files yet; wait for the user to revise or click Proceed.`
	case "review":
		return `SLASH COMMAND /review ACTIVE (egm-review multi-perspective harsh audit):
Inspect ALL relevant project files (read-only) and deliver an uncompromising, evidence-backed engineering review across these 6 lenses:
1. Architecture & Design Critic (scalability, failure modes, coupling, security)
2. Implementation Readiness (ambiguities, missing error handling, edge cases)
3. Codebase Details & Reuse (duplication, dead code, missed existing helpers)
4. Zoom-Out / YAGNI (over-engineering, unnecessary complexity)
5. Style & Clarity (naming, structure, readability)
6. Comprehension Gaps (undocumented assumptions)
Rank every finding by severity ([CRITICAL], [HIGH], [MEDIUM], [LOW]) with exact file paths, line references, and concrete fixes.`
	case "brainstorm":
		return `SLASH COMMAND /brainstorm ACTIVE:
First inspect the codebase (read-only), then formulate 2 to 4 focused design/product questions for the user.
Output a brief intro followed by a fenced JSON block tagged EXACTLY ` + "```kancil-brainstorm" + ` with this schema:
{
  "summary": "Brief codebase context...",
  "questions": [
    {
      "id": "q1",
      "question": "Question text?",
      "options": [
        { "label": "Option A", "recommended": true, "pros": "...", "cons": "..." },
        { "label": "Option B", "recommended": false, "pros": "...", "cons": "..." }
      ]
    }
  ]
}
Rules: maximum 5 options per question, exactly 1 marked "recommended": true, and EVERY option MUST include both "pros" and "cons".`
	default:
		return ""
	}
}

func (s *Service) loadMentionedSkillsContext(ctx context.Context, content string) string {
	matches := skillMentionRegex.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return ""
	}
	seen := make(map[string]bool)
	var parts []string
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		slug := strings.TrimSpace(m[1])
		if slug == "" || seen[slug] {
			continue
		}
		seen[slug] = true
		var skill setupModel.Skill
		if err := s.db.WithContext(ctx).Where("slug = ? AND enabled = ?", slug, true).First(&skill).Error; err != nil {
			continue
		}
		raw, rErr := os.ReadFile(skill.EntryFile)
		if rErr != nil {
			continue
		}
		body := string(raw)
		if len(body) > 6000 {
			body = body[:6000] + "\n...[truncated]"
		}
		parts = append(parts, fmt.Sprintf("### Skill: %s (`%s`)\n%s", skill.Name, skill.Slug, body))
	}
	return strings.Join(parts, "\n\n")
}

func extractArtifactTitle(content, kind string) string {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			title := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			if title != "" {
				if len(title) > 120 {
					return title[:120]
				}
				return title
			}
		}
	}
	if kind == "review" {
		return "Code Review"
	}
	return "Implementation Plan"
}

func (s *Service) saveArtifact(ctx context.Context, sessionID string, projectID *string, kind, content string) *model.ChatArtifact {
	id := uuid.NewString()
	if u, err := uuid.NewV7(); err == nil {
		id = u.String()
	}
	art := model.ChatArtifact{
		ID:        id,
		SessionID: sessionID,
		ProjectID: normalizeProjectIDPtr(projectID),
		Kind:      kind,
		Title:     extractArtifactTitle(content, kind),
		Content:   content,
		Status:    "pending",
	}
	if err := s.db.WithContext(ctx).Create(&art).Error; err != nil {
		return nil
	}
	return &art
}

// ListArtifacts returns persisted Plan and Review artifacts for a project_id and optional kind.
func (s *Service) ListArtifacts(ctx context.Context, projectID, kind string) ([]model.ChatArtifact, error) {
	clean := strings.TrimSpace(projectID)
	q := s.db.WithContext(ctx)
	if clean == "" {
		q = q.Where("project_id IS NULL")
	} else {
		q = q.Where("project_id = ?", clean)
	}
	if k := strings.TrimSpace(kind); k != "" {
		q = q.Where("kind = ?", k)
	}
	var rows []model.ChatArtifact
	if err := q.Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// MarkArtifactStatus updates a persisted artifact's status.
func (s *Service) MarkArtifactStatus(ctx context.Context, id, status string) (model.ChatArtifact, error) {
	var art model.ChatArtifact
	if err := s.db.WithContext(ctx).First(&art, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return model.ChatArtifact{}, err
	}
	art.Status = status
	if err := s.db.WithContext(ctx).Save(&art).Error; err != nil {
		return model.ChatArtifact{}, err
	}
	return art, nil
}

// DeleteArtifact removes a persisted artifact by ID.
func (s *Service) DeleteArtifact(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&model.ChatArtifact{}, "id = ?", strings.TrimSpace(id)).Error
}

// DetectRequestedLanguage detects explicit in-session language switch requests.
func DetectRequestedLanguage(content string) string {
	lower := strings.ToLower(strings.TrimSpace(content))
	if lower == "" {
		return ""
	}
	hasIntent := false
	for _, kw := range []string{
		"bahasa ", "speak ", "use ", "switch", "reply in", "respond in",
		"pakai", "gunakan", "ganti", "ubah", "jawab", "ngomong", "bisa ", "in ", "ke ",
	} {
		if strings.Contains(lower, kw) {
			hasIntent = true
			break
		}
	}
	if !hasIntent {
		return ""
	}

	targets := []struct {
		code  string
		terms []string
	}{
		{"id", []string{"bahasa indonesia", "indonesian", "bhs indo", "bhs indonesia", "ke indonesia"}},
		{"en", []string{"bahasa inggris", "english", "inggris"}},
		{"ja", []string{"bahasa jepang", "japanese", "nihongo", "日本語"}},
		{"zh", []string{"bahasa china", "bahasa mandarin", "mandarin", "chinese", "中文"}},
		{"ar", []string{"bahasa arab", "arabic", "العربية"}},
		{"ru", []string{"bahasa rusia", "russian", "русский"}},
	}
	for _, t := range targets {
		for _, term := range t.terms {
			if strings.Contains(lower, term) {
				return t.code
			}
		}
	}
	return ""
}

func (s *Service) resolveAndPersistSessionLanguage(ctx context.Context, session *model.ChatSession, reqLang, content string) string {
	lang := strings.TrimSpace(session.Language)
	if lang == "" {
		lang = strings.TrimSpace(reqLang)
		if lang == "" {
			var langSetting settingsModel.Setting
			if err := s.db.WithContext(ctx).First(&langSetting, "key = ?", "default_language").Error; err == nil {
				lang = strings.TrimSpace(langSetting.Value)
			}
		}
	}
	if switched := DetectRequestedLanguage(content); switched != "" {
		lang = switched
	}
	if lang != "" && lang != session.Language {
		session.Language = lang
		_ = s.db.WithContext(ctx).
			Model(&model.ChatSession{}).
			Where("id = ?", session.ID).
			Update("language", lang).Error
	}
	return lang
}

func (s *Service) indexTurnToSessionVector(ctx context.Context, sessionID string, msgID uint, userText, assistantText string) {
	if s.embedder == nil || !s.embedder.IsReady() || s.sessionVec == nil {
		return
	}
	turnText := fmt.Sprintf("User: %s\nAssistant: %s", strings.TrimSpace(userText), strings.TrimSpace(assistantText))
	vecs, err := s.embedder.Embed(ctx, []string{turnText})
	if err != nil || len(vecs) == 0 {
		return
	}
	_, _ = s.sessionVec.Upsert(ctx, vector.UpsertInput{
		Namespace: sessionID,
		SourceID:  fmt.Sprintf("%s:%d", sessionID, msgID),
		Content:   turnText,
		Vector:    vecs[0],
	})
}

func (s *Service) buildHistoryWithVectorRecall(ctx context.Context, sessionID, query string, history []model.ChatMessage) []model.ChatMessage {
	const recentWindow = 10
	if len(history) <= recentWindow {
		return history
	}
	recent := history[len(history)-recentWindow:]
	if s.embedder == nil || !s.embedder.IsReady() || s.sessionVec == nil {
		return recent
	}
	vecs, err := s.embedder.Embed(ctx, []string{query})
	if err != nil || len(vecs) == 0 {
		return recent
	}
	matches, err := s.sessionVec.Search(ctx, sessionID, vecs[0], 4)
	if err != nil || len(matches) == 0 {
		return recent
	}
	var recalled []string
	for _, m := range matches {
		if strings.TrimSpace(m.Document.Content) != "" {
			recalled = append(recalled, m.Document.Content)
		}
	}
	if len(recalled) == 0 {
		return recent
	}
	out := make([]model.ChatMessage, 0, len(recent)+1)
	out = append(out, model.ChatMessage{
		Role:    "assistant",
		Content: "Relevant earlier conversation context:\n" + strings.Join(recalled, "\n---\n"),
	})
	out = append(out, recent...)
	return out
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

	activeProviders, _, validRouters := s.loadProvidersAndRouters(ctx)
	orchProv, orchModelName, _ := s.resolveOrchestratorWithSettings(ctx, activeProviders, validRouters)
	if orchProv != nil && orchModelName != "" {
		llmCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()

		if llm, lErr := agent.NewLLM(llmCtx, agent.ProviderConfig{
			ProviderType: orchProv.ProviderType,
			APIKey:       orchProv.APIKey,
			BaseURL:      orchProv.BaseURL,
			ModelName:    orchModelName,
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
			if resp, gErr := agent.GeneratePromptWithRetry(
				llmCtx,
				llm,
				instruction,
				agent.FastCallOptions(128, llms.WithTemperature(0.2)),
				[]llms.CallOption{llms.WithMaxTokens(256), llms.WithTemperature(0.2)},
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

// ModelCandidate describes one concrete provider/model execution target inside a routing chain.
type ModelCandidate struct {
	Provider     setupModel.AIProvider
	ModelName    string
	EffortLevel  string
	RouterName   string
	RouterPrompt string
}

func toThinkingEffort(level string) llms.ThinkingEffort {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "low":
		return llms.ThinkingEffortLow
	case "medium":
		return llms.ThinkingEffortMedium
	case "high":
		return llms.ThinkingEffortHigh
	case "xhigh":
		return llms.ThinkingEffortXHigh
	default:
		return ""
	}
}

func recordModelUsage(usages *[]model.ChatModelUsage, routerName, provider, modelName string) {
	if usages == nil || strings.TrimSpace(modelName) == "" {
		return
	}
	for i := range *usages {
		if strings.EqualFold((*usages)[i].Provider, provider) &&
			strings.EqualFold((*usages)[i].Model, modelName) &&
			strings.EqualFold((*usages)[i].RouterName, routerName) {
			(*usages)[i].Calls++
			return
		}
	}
	*usages = append(*usages, model.ChatModelUsage{
		RouterName: routerName,
		Provider:   provider,
		Model:      modelName,
		Calls:      1,
	})
}

// SelectRouterWithOrchestrator asks the orchestrator LLM to compare userPrompt against all routers
// and returns the matched router or nil when none fits ("NONE").
func SelectRouterWithOrchestrator(
	ctx context.Context,
	orchLLM llms.Model,
	routers []modelsModel.ModelRouter,
	userPrompt string,
	orchEffort string,
) (*modelsModel.ModelRouter, error) {
	if orchLLM == nil || len(routers) == 0 {
		return nil, nil
	}
	effort := toThinkingEffort(orchEffort)
	if effort == "" {
		effort = llms.ThinkingEffortLow
	}
	var sb strings.Builder
	sb.WriteString("Available routers:\n")
	for _, r := range routers {
		fmt.Fprintf(&sb, "- %s: %s\n", r.Name, strings.TrimSpace(r.SystemPrompt))
	}
	sb.WriteString("\nUser prompt:\n" + userPrompt + "\n\n")
	sb.WriteString("Instructions:\n")
	sb.WriteString("- Classify the user prompt carefully against each router's name and description.\n")
	sb.WriteString("- Casual greetings, small talk, or everyday questions without coding/technical work (e.g. \"halo\", \"hi\", \"hello\", \"apa kabar\") MUST NOT route to specialized coding routers like \"Coding\"; choose a general/everyday router (such as \"General\") if listed, or reply \"NONE\" if only narrow specialist routers exist.\n")
	sb.WriteString("- Choose a domain specialist router ONLY when the user prompt clearly asks for that domain.\n")
	sb.WriteString("- Reply ONLY with the exact matching router name from the list above, or \"NONE\".")

	primaryOpts := []llms.CallOption{
		llms.WithThinkingEffort(effort),
		llms.WithReturnThinking(false),
		llms.WithMaxTokens(1024),
		llms.WithTemperature(0),
	}
	fallbackOpts := []llms.CallOption{
		llms.WithMaxTokens(2048),
		llms.WithTemperature(0),
	}
	resp, err := agent.GeneratePromptWithRetry(ctx, orchLLM, sb.String(), primaryOpts, fallbackOpts)
	if err != nil {
		return nil, err
	}
	pick := strings.Trim(strings.TrimSpace(strings.Split(resp, "\n")[0]), "\"'`*.")
	if pick == "" || strings.EqualFold(pick, "NONE") || strings.Contains(strings.ToUpper(pick), "NONE") && len(pick) <= 12 {
		return nil, nil
	}
	for i := range routers {
		if strings.EqualFold(pick, strings.TrimSpace(routers[i].Name)) {
			return &routers[i], nil
		}
	}
	lowerPick := strings.ToLower(pick)
	for i := range routers {
		if strings.Contains(lowerPick, strings.ToLower(strings.TrimSpace(routers[i].Name))) {
			return &routers[i], nil
		}
	}
	return nil, nil
}

// BuildExecutionCandidates expands a matched router's priority entries + FallbackMode into concrete ModelCandidates.
// When matched is nil and orchProv is configured, the Orchestrator Model itself is returned directly.
func BuildExecutionCandidates(
	activeProviders []setupModel.AIProvider,
	allRouters []modelsModel.ModelRouter,
	matched *modelsModel.ModelRouter,
	orchProv *setupModel.AIProvider,
	orchModelName string,
	orchEffort string,
) []ModelCandidate {
	if len(activeProviders) == 0 {
		return nil
	}
	provByType := make(map[string]setupModel.AIProvider, len(activeProviders))
	provByID := make(map[uint]setupModel.AIProvider, len(activeProviders))
	for _, p := range activeProviders {
		provByType[p.ProviderType] = p
		provByID[p.ID] = p
	}

	buildOrchCandidate := func() *ModelCandidate {
		if orchProv == nil {
			return nil
		}
		m := strings.TrimSpace(orchModelName)
		if m == "" {
			m = strings.TrimSpace(orchProv.ModelName)
		}
		if m == "" {
			return nil
		}
		eff := strings.TrimSpace(orchEffort)
		if eff == "" {
			eff = "low"
		}
		return &ModelCandidate{
			Provider:    *orchProv,
			ModelName:   m,
			EffortLevel: eff,
			RouterName:  "Orchestrator",
		}
	}

	buildDirectFallback := func() []ModelCandidate {
		if oc := buildOrchCandidate(); oc != nil {
			return []ModelCandidate{*oc}
		}
		def := activeProviders[0]
		if strings.TrimSpace(def.ModelName) == "" {
			return nil
		}
		return []ModelCandidate{{
			Provider:    def,
			ModelName:   def.ModelName,
			EffortLevel: "medium",
			RouterName:  "Default",
		}}
	}

	if matched == nil {
		return buildDirectFallback()
	}

	routerByID := make(map[string]modelsModel.ModelRouter, len(allRouters))
	for _, r := range allRouters {
		routerByID[r.ID] = r
	}

	var cands []ModelCandidate
	visited := make(map[string]bool)
	var appendRouterEntries func(r modelsModel.ModelRouter)
	appendRouterEntries = func(r modelsModel.ModelRouter) {
		if visited[r.ID] {
			return
		}
		visited[r.ID] = true
		for _, e := range r.Entries {
			p, ok := provByID[e.ProviderID]
			if !ok {
				p, ok = provByType[e.ProviderType]
			}
			if ok {
				cands = append(cands, ModelCandidate{
					Provider:     p,
					ModelName:    e.ModelName,
					EffortLevel:  e.EffortLevel,
					RouterName:   r.Name,
					RouterPrompt: r.SystemPrompt,
				})
			}
		}
		switch strings.ToLower(strings.TrimSpace(r.FallbackMode)) {
		case "router":
			if nextR, ok := routerByID[strings.TrimSpace(r.FallbackRouterID)]; ok {
				appendRouterEntries(nextR)
			}
		case "orchestrator":
			if oc := buildOrchCandidate(); oc != nil {
				cands = append(cands, *oc)
			} else if def := activeProviders[0]; strings.TrimSpace(def.ModelName) != "" {
				cands = append(cands, ModelCandidate{
					Provider:    def,
					ModelName:   def.ModelName,
					EffortLevel: "low",
					RouterName:  "Orchestrator",
				})
			}
		}
	}
	appendRouterEntries(*matched)
	if len(cands) == 0 {
		return buildDirectFallback()
	}
	return cands
}

// ResolveOrchestratorFromData determines which provider, model, and effort level execute orchestrator classification.
// If explicit orchestrator settings or provider default models are empty, it cascades to configured router entries
// so classification still runs rather than bypassing the orchestrator.
func ResolveOrchestratorFromData(
	activeProviders []setupModel.AIProvider,
	validRouters []modelsModel.ModelRouter,
	savedProviderID uint,
	savedProviderType, savedModelName, savedEffort string,
) (*setupModel.AIProvider, string, string) {
	if len(activeProviders) == 0 {
		return nil, "", "low"
	}
	provByID := make(map[uint]setupModel.AIProvider, len(activeProviders))
	provByType := make(map[string]setupModel.AIProvider, len(activeProviders))
	for _, p := range activeProviders {
		provByID[p.ID] = p
		provByType[p.ProviderType] = p
	}

	eff := strings.TrimSpace(savedEffort)
	if eff == "" {
		eff = "low"
	}

	// 1. Saved orchestrator setting with explicit provider & model
	if savedModel := strings.TrimSpace(savedModelName); savedModel != "" {
		if p, ok := provByID[savedProviderID]; ok {
			return &p, savedModel, eff
		}
		if p, ok := provByType[strings.TrimSpace(savedProviderType)]; ok {
			return &p, savedModel, eff
		}
	}

	// 2. Saved orchestrator provider's default model or any active provider with a default model
	if p, ok := provByID[savedProviderID]; ok && strings.TrimSpace(p.ModelName) != "" {
		return &p, strings.TrimSpace(p.ModelName), eff
	}
	if p, ok := provByType[strings.TrimSpace(savedProviderType)]; ok && strings.TrimSpace(p.ModelName) != "" {
		return &p, strings.TrimSpace(p.ModelName), eff
	}
	for i := range activeProviders {
		if strings.TrimSpace(activeProviders[i].ModelName) != "" {
			return &activeProviders[i], strings.TrimSpace(activeProviders[i].ModelName), eff
		}
	}

	// 3. Cascade to active router entries (prefer non-coding / general router entries first)
	pickFromRouters := func(preferGeneral bool) (*setupModel.AIProvider, string) {
		for _, r := range validRouters {
			lower := strings.ToLower(strings.TrimSpace(r.Name))
			isGen := strings.Contains(lower, "general") || strings.Contains(lower, "default") || strings.Contains(lower, "chat")
			if preferGeneral != isGen {
				continue
			}
			for _, e := range r.Entries {
				if strings.TrimSpace(e.ModelName) == "" {
					continue
				}
				if p, ok := provByID[e.ProviderID]; ok {
					return &p, strings.TrimSpace(e.ModelName)
				}
				if p, ok := provByType[e.ProviderType]; ok {
					return &p, strings.TrimSpace(e.ModelName)
				}
			}
		}
		return nil, ""
	}
	if p, m := pickFromRouters(true); p != nil && m != "" {
		return p, m, eff
	}
	if p, m := pickFromRouters(false); p != nil && m != "" {
		return p, m, eff
	}

	return &activeProviders[0], "", eff
}

// FindFallbackGeneralRouter selects a non-specialist ("General" / "Default") router when orchestrator LLM classification
// is unavailable, avoiding blindly routing everyday prompts to coding specialists.
func FindFallbackGeneralRouter(validRouters []modelsModel.ModelRouter) *modelsModel.ModelRouter {
	for i := range validRouters {
		lower := strings.ToLower(strings.TrimSpace(validRouters[i].Name))
		if strings.Contains(lower, "general") || strings.Contains(lower, "default") {
			return &validRouters[i]
		}
	}
	return nil
}

func (s *Service) loadProvidersAndRouters(ctx context.Context) ([]setupModel.AIProvider, []modelsModel.ModelRouter, []modelsModel.ModelRouter) {
	var activeProviders []setupModel.AIProvider
	_ = s.db.WithContext(ctx).Where("is_active = ?", true).Order("id asc").Find(&activeProviders).Error
	if len(activeProviders) == 0 {
		return nil, nil, nil
	}
	provByID := make(map[uint]setupModel.AIProvider, len(activeProviders))
	provByType := make(map[string]setupModel.AIProvider, len(activeProviders))
	for _, p := range activeProviders {
		provByID[p.ID] = p
		provByType[p.ProviderType] = p
	}

	var routers []modelsModel.ModelRouter
	_ = s.db.WithContext(ctx).
		Preload("Entries", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc, created_at asc")
		}).
		Order("sort_order asc, created_at asc").
		Find(&routers).Error

	hasActiveEntry := func(r modelsModel.ModelRouter) bool {
		for _, e := range r.Entries {
			if strings.TrimSpace(e.ModelName) == "" {
				continue
			}
			if _, ok := provByID[e.ProviderID]; ok {
				return true
			}
			if _, ok := provByType[e.ProviderType]; ok {
				return true
			}
		}
		return false
	}

	var validRouters []modelsModel.ModelRouter
	for _, r := range routers {
		if hasActiveEntry(r) {
			validRouters = append(validRouters, r)
		}
	}
	return activeProviders, routers, validRouters
}

func (s *Service) resolveOrchestratorWithSettings(
	ctx context.Context,
	activeProviders []setupModel.AIProvider,
	validRouters []modelsModel.ModelRouter,
) (*setupModel.AIProvider, string, string) {
	var orchIDSetting, orchType, orchModel, orchEffort settingsModel.Setting
	_ = s.db.WithContext(ctx).First(&orchIDSetting, "key = ?", "orchestrator_provider_id").Error
	_ = s.db.WithContext(ctx).First(&orchType, "key = ?", "orchestrator_provider_type").Error
	_ = s.db.WithContext(ctx).First(&orchModel, "key = ?", "orchestrator_model_name").Error
	_ = s.db.WithContext(ctx).First(&orchEffort, "key = ?", "orchestrator_effort").Error
	orchPID, _ := strconv.ParseUint(strings.TrimSpace(orchIDSetting.Value), 10, 64)

	return ResolveOrchestratorFromData(
		activeProviders,
		validRouters,
		uint(orchPID),
		orchType.Value,
		orchModel.Value,
		orchEffort.Value,
	)
}

func (s *Service) resolveExecutionPlan(ctx context.Context, userPrompt string, usages *[]model.ChatModelUsage) []ModelCandidate {
	activeProviders, routers, validRouters := s.loadProvidersAndRouters(ctx)
	if len(activeProviders) == 0 {
		return nil
	}

	orchProvPtr, orchModelName, resolvedEffort := s.resolveOrchestratorWithSettings(ctx, activeProviders, validRouters)
	if orchProvPtr != nil && orchModelName == "" {
		listCtx, listCancel := context.WithTimeout(ctx, 8*time.Second)
		modelsList, _ := agent.ListProviderModels(listCtx, agent.ProviderConfig{
			ProviderType: orchProvPtr.ProviderType,
			APIKey:       orchProvPtr.APIKey,
			BaseURL:      orchProvPtr.BaseURL,
		})
		listCancel()
		if len(modelsList) > 0 {
			orchModelName = strings.TrimSpace(modelsList[0])
		}
	}

	var matched *modelsModel.ModelRouter
	if len(validRouters) > 0 {
		if orchProvPtr != nil && orchModelName != "" {
			orchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			if orchLLM, err := agent.NewLLM(orchCtx, agent.ProviderConfig{
				ProviderType: orchProvPtr.ProviderType,
				APIKey:       orchProvPtr.APIKey,
				BaseURL:      orchProvPtr.BaseURL,
				ModelName:    orchModelName,
			}); err == nil {
				recordModelUsage(usages, "Orchestrator", orchProvPtr.ProviderType, orchModelName)
				selectedRouter, selErr := SelectRouterWithOrchestrator(orchCtx, orchLLM, validRouters, userPrompt, resolvedEffort)
				if selErr == nil {
					matched = selectedRouter
				} else {
					matched = FindFallbackGeneralRouter(validRouters)
				}
			} else {
				matched = FindFallbackGeneralRouter(validRouters)
			}
		} else {
			matched = FindFallbackGeneralRouter(validRouters)
		}
		if matched == nil && orchModelName == "" {
			matched = &validRouters[0]
		}
	}

	return BuildExecutionCandidates(activeProviders, routers, matched, orchProvPtr, orchModelName, resolvedEffort)
}

func (s *Service) generateAssistantTurn(ctx context.Context, projectPath, reqLang, executionMode, command, skillContext string, history []model.ChatMessage, onEvent StreamEventFunc) (string, model.ChatTracePayload) {
	started := time.Now()
	trace := model.ChatTracePayload{
		ThinkingSteps:  []string{},
		ReasoningItems: []model.ChatReasoningStep{},
		ToolCalls:      []model.ChatToolRecord{},
		ModelUsages:    []model.ChatModelUsage{},
	}

	lastPrompt := ""
	if len(history) > 0 {
		lastPrompt = history[len(history)-1].Content
	}
	candidates := s.resolveExecutionPlan(ctx, lastPrompt, &trace.ModelUsages)
	if len(trace.ModelUsages) > 0 && onEvent != nil {
		if rawUsages, err := json.Marshal(trace.ModelUsages); err == nil {
			onEvent("model_usage", "", string(rawUsages))
		}
	}
	if len(candidates) == 0 {
		trace.DurationMs = time.Since(started).Milliseconds()
		return "No active AI provider configured yet. Please configure one in Models.", trace
	}

	turnCtx, turnCancel := context.WithTimeout(ctx, 15*time.Minute)
	defer turnCancel()

	var sysSetting settingsModel.Setting
	basePersona := "You are Kancil AI, a concise and helpful engineering assistant."
	if err := s.db.WithContext(ctx).First(&sysSetting, "key = ?", "persona_prompt").Error; err == nil && strings.TrimSpace(sysSetting.Value) != "" {
		basePersona = strings.TrimSpace(sysSetting.Value)
	}

	activeLang := strings.TrimSpace(reqLang)
	if activeLang == "" {
		var langSetting settingsModel.Setting
		if err := s.db.WithContext(ctx).First(&langSetting, "key = ?", "default_language").Error; err == nil {
			activeLang = strings.TrimSpace(langSetting.Value)
		}
	}
	var suffixSys strings.Builder
	if activeLang != "" {
		fmt.Fprintf(&suffixSys, "\n\nActive session language: %s. Respond in this language. If the user asks to switch to another language, respond in that requested language.", languageDisplayName(activeLang))
	}

	var allTools []llms.Tool
	var allExecs map[string]tools.WorkspaceToolExecutor
	isProject := strings.TrimSpace(projectPath) != ""
	if isProject {
		allTools, allExecs = tools.BuildWorkspaceTools(projectPath)
	} else {
		allTools, allExecs = tools.BuildFreeTools()
	}

	var llmTools []llms.Tool
	var toolExecutors map[string]tools.WorkspaceToolExecutor
	if command == "plan" || command == "review" || command == "brainstorm" {
		readOnlySet := map[string]bool{"list_files": true, "read_file": true, "search_files": true}
		toolExecutors = make(map[string]tools.WorkspaceToolExecutor)
		for _, t := range allTools {
			if t.Function != nil && readOnlySet[t.Function.Name] {
				llmTools = append(llmTools, t)
				if fn, ok := allExecs[t.Function.Name]; ok {
					toolExecutors[t.Function.Name] = fn
				}
			}
		}
		if isProject {
			fmt.Fprintf(&suffixSys, "\nActive project folder: %s. Use read-only tools (list_files, read_file, search_files) to inspect the codebase. Do NOT modify files.", projectPath)
		} else {
			suffixSys.WriteString("\nNo-folder mode: you have read-only filesystem tools (list_files, read_file, search_files) across the system. Do NOT modify files.")
		}
	} else {
		llmTools, toolExecutors = allTools, allExecs
		if isProject {
			fmt.Fprintf(&suffixSys, "\nActive project folder: %s. You have workspace file, folder, and terminal tools (list_files, read_file, write_file, edit_file, delete_path, rename_or_move, create_folder, search_files, execute_command) sandboxed to this project. Use them directly when asked to inspect, edit, or run commands in the project.", projectPath)
		} else {
			suffixSys.WriteString("\nNo-folder mode: you have unrestricted filesystem and shell tools (list_files, read_file, write_file, edit_file, delete_path, rename_or_move, create_folder, search_files, execute_command). You can search, inspect, edit files anywhere on the machine, and run shell commands directly.")
		}
	}

	if strings.TrimSpace(skillContext) != "" {
		suffixSys.WriteString("\n\nActivated Skill Instructions:\n" + skillContext)
	}
	if cmdInstr := buildSlashCommandInstruction(command); cmdInstr != "" {
		suffixSys.WriteString("\n\n" + cmdInstr)
	}

	buildSystemPrompt := func(routerName, routerPrompt string) string {
		if strings.TrimSpace(routerPrompt) == "" {
			return basePersona + suffixSys.String()
		}
		return basePersona + fmt.Sprintf("\n\nRouter (%s) Instructions:\n%s", routerName, strings.TrimSpace(routerPrompt)) + suffixSys.String()
	}

	var reasoningBuf strings.Builder
	var thinkingBuf strings.Builder
	var finalContent strings.Builder
	var lastErr error
	var lastSysPrompt string
	succeeded := false

	for _, cand := range candidates {
		trace.RouterName = cand.RouterName
		trace.Provider = cand.Provider.ProviderType
		trace.Model = cand.ModelName
		if onEvent != nil {
			if rawRoute, err := json.Marshal(map[string]string{
				"router_name": cand.RouterName,
				"provider":    cand.Provider.ProviderType,
				"model":       cand.ModelName,
			}); err == nil {
				onEvent("routing", cand.RouterName, string(rawRoute))
			}
		}

		llm, err := agent.NewLLM(turnCtx, agent.ProviderConfig{
			ProviderType: cand.Provider.ProviderType,
			APIKey:       cand.Provider.APIKey,
			BaseURL:      cand.Provider.BaseURL,
			ModelName:    cand.ModelName,
		})
		if err != nil {
			lastErr = err
			continue
		}

		candSysPrompt := buildSystemPrompt(cand.RouterName, cand.RouterPrompt)
		lastSysPrompt = candSysPrompt
		msgs := []llms.MessageContent{
			llms.TextParts(llms.ChatMessageTypeSystem, candSysPrompt),
		}
		for _, m := range history {
			role := llms.ChatMessageTypeHuman
			if m.Role == "assistant" {
				role = llms.ChatMessageTypeAI
			}
			msgs = append(msgs, llms.TextParts(role, m.Content))
		}

		reasoningBuf.Reset()
		thinkingBuf.Reset()
		finalContent.Reset()
		var candReasoningItems []model.ChatReasoningStep
		var candToolCalls []model.ChatToolRecord

		candFailedAtStart := false
		const maxToolRounds = 16
		for round := range maxToolRounds {
			recordModelUsage(&trace.ModelUsages, cand.RouterName, cand.Provider.ProviderType, cand.ModelName)
			if onEvent != nil {
				if rawUsages, err := json.Marshal(trace.ModelUsages); err == nil {
					onEvent("model_usage", "", string(rawUsages))
				}
			}

			var inThinkTag bool
			var tagCarry string
			var roundText strings.Builder
			var roundReasoning strings.Builder

			callOpts := []llms.CallOption{}
			if eff := toThinkingEffort(cand.EffortLevel); eff != "" {
				callOpts = append(callOpts, llms.WithThinkingEffort(eff))
			}
			if len(llmTools) > 0 {
				callOpts = append(callOpts, llms.WithTools(llmTools))
			}
			callOpts = append(callOpts,
				llms.WithStreamingReasoningFunc(func(_ context.Context, reasoningChunk, _ []byte) error {
					if len(reasoningChunk) > 0 {
						chunkStr := string(reasoningChunk)
						reasoningBuf.WriteString(chunkStr)
						roundReasoning.WriteString(chunkStr)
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

			roundCtx, roundCancel := context.WithTimeout(turnCtx, 120*time.Second)
			resp, genErr := llm.GenerateContent(roundCtx, msgs, callOpts...)
			roundCancel()
			if genErr != nil || len(resp.Choices) == 0 {
				if genErr != nil {
					lastErr = genErr
				} else {
					lastErr = errors.New("empty response from provider")
				}
				if round == 0 && roundText.Len() == 0 {
					candFailedAtStart = true
					break
				}
				trace.DurationMs = time.Since(started).Milliseconds()
				trace.ToolCalls = candToolCalls
				trace.ToolCallsCount = len(candToolCalls)
				trace.ReasoningItems = candReasoningItems
				return fmt.Sprintf("Provider error: %v", lastErr), trace
			}

			choice := resp.Choices[0]
			extractUsageIntoTrace(choice.GenerationInfo, &trace)

			cleanContent, extractedThink := extractThinkBlocks(choice.Content)
			if len(choice.ToolCalls) == 0 && strings.TrimSpace(cleanContent) == "" && round == 0 {
				lastErr = errors.New("empty response content from model")
				candFailedAtStart = true
				break
			}
			for _, th := range extractedThink {
				trace.ThinkingChars += len(th)
				trace.ThinkingSteps = append(trace.ThinkingSteps, th)
				candReasoningItems = append(candReasoningItems, model.ChatReasoningStep{
					Content:    th,
					RouterName: cand.RouterName,
					Provider:   cand.Provider.ProviderType,
					Model:      cand.ModelName,
				})
			}
			if rChunk := strings.TrimSpace(roundReasoning.String()); rChunk != "" {
				candReasoningItems = append(candReasoningItems, model.ChatReasoningStep{
					Content:    rChunk,
					RouterName: cand.RouterName,
					Provider:   cand.Provider.ProviderType,
					Model:      cand.ModelName,
				})
			}

			if len(choice.ToolCalls) == 0 || round == maxToolRounds-1 {
				finalContent.WriteString(cleanContent)
				succeeded = true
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
					approved := true
					if needsApproval, reason := tools.RequiresApproval(executionMode, toolName, toolArgs); needsApproval && s.approvals != nil {
						approvalID := uuid.NewString()
						ch := s.approvals.register(approvalID)
						payloadBytes, _ := json.Marshal(map[string]string{
							"approval_id": approvalID,
							"tool_name":   toolName,
							"tool_input":  toolArgs,
							"reason":      reason,
						})
						if onEvent != nil {
							onEvent("approval_required", approvalID, string(payloadBytes))
						}
						select {
						case approved = <-ch:
						case <-turnCtx.Done():
							s.approvals.unregister(approvalID)
							approved = false
						}
					}
					if !approved {
						status = "error"
						out = "Action denied by user."
					} else {
						res, execErr := execFn(turnCtx, toolArgs)
						if execErr != nil {
							status = "error"
							out = fmt.Sprintf("Error: %v", execErr)
						} else {
							out = res
						}
					}
				} else {
					status = "error"
					out = fmt.Sprintf("Unknown tool: %s", toolName)
				}
				if onEvent != nil {
					onEvent("tool_result", toolName, out)
				}
				candToolCalls = append(candToolCalls, model.ChatToolRecord{
					ID:         tc.ID,
					Name:       toolName,
					Input:      toolArgs,
					Output:     out,
					Status:     status,
					RouterName: cand.RouterName,
					Provider:   cand.Provider.ProviderType,
					Model:      cand.ModelName,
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

		if succeeded {
			trace.ToolCalls = candToolCalls
			trace.ReasoningItems = candReasoningItems
			break
		}
		if !candFailedAtStart {
			trace.ToolCalls = candToolCalls
			trace.ReasoningItems = candReasoningItems
			break
		}
	}

	if !succeeded {
		trace.DurationMs = time.Since(started).Milliseconds()
		return fmt.Sprintf("All router models failed. Last error: %v", lastErr), trace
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
			if len(trace.ReasoningItems) == 0 {
				trace.ReasoningItems = append(trace.ReasoningItems, model.ChatReasoningStep{
					Content:    trimmed,
					RouterName: trace.RouterName,
					Provider:   trace.Provider,
					Model:      trace.Model,
				})
			}
		}
	}

	trace.ToolCallsCount = len(trace.ToolCalls)
	replyStr := strings.TrimSpace(finalContent.String())
	if trace.PromptTokens == 0 {
		var totalChars int
		for _, m := range history {
			totalChars += len(m.Content)
		}
		trace.PromptTokens = (len(lastSysPrompt) + totalChars) / 4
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
