package model

import "time"

// ChatSession persists registered chat sessions in master.db.
// project_id == nil indicates a free "no folder" / "no project" session.
type ChatSession struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	Title     string    `gorm:"size:255;not null" json:"title"`
	ProjectID *string   `gorm:"size:64;index" json:"project_id"`
	Language  string    `gorm:"size:32;not null;default:''" json:"language"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (ChatSession) TableName() string {
	return "chat_sessions"
}

// ChatMessage persists individual user/assistant messages belonging to a ChatSession.
type ChatMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SessionID string    `gorm:"size:64;not null;index" json:"session_id"`
	Role      string    `gorm:"size:32;not null" json:"role"` // user | assistant | system
	Content   string    `gorm:"type:text;not null" json:"content"`
	TraceJSON string    `gorm:"type:text" json:"trace_json,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ChatToolRecord stores a single executed tool call for persistence in trace_json.
type ChatToolRecord struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Input      string `json:"input"`
	Output     string `json:"output"`
	Status     string `json:"status"`
	RouterName string `json:"router_name,omitempty"`
	Provider   string `json:"provider,omitempty"`
	Model      string `json:"model,omitempty"`
}

// ChatReasoningStep stores a thinking/reasoning block with its routing attribution.
type ChatReasoningStep struct {
	Content    string `json:"content"`
	RouterName string `json:"router_name,omitempty"`
	Provider   string `json:"provider,omitempty"`
	Model      string `json:"model,omitempty"`
}

// ChatModelUsage tracks total invocation count of a provider + model inside a session turn.
type ChatModelUsage struct {
	RouterName string `json:"router_name,omitempty"`
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	Calls      int    `json:"calls"`
}

// ChatTracePayload stores structured thinking/reasoning steps, model call counts, and token telemetry for an assistant turn.
type ChatTracePayload struct {
	ThinkingSteps    []string            `json:"thinking_steps,omitempty"`
	ReasoningItems   []ChatReasoningStep `json:"reasoning_items,omitempty"`
	ToolCalls        []ChatToolRecord    `json:"tool_calls,omitempty"`
	ModelUsages      []ChatModelUsage    `json:"model_usages,omitempty"`
	ReasoningChars   int                 `json:"reasoning_chars"`
	ThinkingChars    int                 `json:"thinking_chars"`
	ToolCallsCount   int                 `json:"tool_calls_count"`
	PromptTokens     int                 `json:"prompt_tokens"`
	CompletionTokens int                 `json:"completion_tokens"`
	CachedTokens     int                 `json:"cached_tokens"`
	DurationMs       int64               `json:"duration_ms"`
	RouterName       string              `json:"router_name,omitempty"`
	Provider         string              `json:"provider,omitempty"`
	Model            string              `json:"model,omitempty"`
}

// TableName sets the SQLite table name.
func (ChatMessage) TableName() string {
	return "chat_messages"
}

// CreateSessionRequest registers a new chat session on its first prompt.
type CreateSessionRequest struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	ProjectID *string `json:"project_id"`
}

// ChatArtifact persists generated Implementation Plans and Code Reviews in master.db.
type ChatArtifact struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	SessionID string    `gorm:"size:64;not null;index" json:"session_id"`
	ProjectID *string   `gorm:"size:64;index" json:"project_id"`
	Kind      string    `gorm:"size:32;not null" json:"kind"` // plan | review
	Title       string    `gorm:"size:255;not null" json:"title"`
	Content     string    `gorm:"type:text;not null" json:"content"`
	Status      string    `gorm:"size:32;not null;default:'pending'" json:"status"` // pending | approved | executed
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (ChatArtifact) TableName() string {
	return "chat_artifacts"
}

// SendMessageRequest sends a user prompt to an existing session.
type SendMessageRequest struct {
	Content       string `json:"content" validate:"required"`
	Language      string `json:"language"`
	ExecutionMode string `json:"execution_mode"` // review | auto | turbo
	Command       string `json:"command"`        // plan | review | brainstorm
}

// ToolApprovalRequest submits a user decision for a pending tool approval prompt.
type ToolApprovalRequest struct {
	ApprovalID string `json:"approval_id" validate:"required"`
	Approved   bool   `json:"approved"`
}

// SendMessageResponse returns both saved messages for the turn.
type SendMessageResponse struct {
	UserMessage      ChatMessage `json:"user_message"`
	AssistantMessage ChatMessage `json:"assistant_message"`
}

// GenerateTitleRequest generates a concise title from the first prompt.
type GenerateTitleRequest struct {
	Prompt   string `json:"prompt" validate:"required"`
	Language string `json:"language"`
}
