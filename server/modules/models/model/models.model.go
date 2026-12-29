package model

import "time"

// ModelRouter defines a named routing profile (e.g. Coding, Research, Learning) with its own system prompt and fallback model list.
type ModelRouter struct {
	ID               string             `gorm:"primaryKey;size:64" json:"id"`
	Name             string             `gorm:"size:128;not null" json:"name"`
	SystemPrompt     string             `gorm:"type:text" json:"system_prompt"`
	FallbackMode     string             `gorm:"size:32;not null;default:'error'" json:"fallback_mode"` // error | router | orchestrator
	FallbackRouterID string             `gorm:"size:64;not null;default:''" json:"fallback_router_id"`
	SortOrder        int                `gorm:"not null;default:0" json:"sort_order"`
	Entries          []ModelRouterEntry `gorm:"foreignKey:RouterID;constraint:OnDelete:CASCADE;" json:"entries"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (ModelRouter) TableName() string {
	return "model_routers"
}

// ModelRouterEntry represents one prioritized provider+model+effort entry inside a ModelRouter.
type ModelRouterEntry struct {
	ID           string    `gorm:"primaryKey;size:64" json:"id"`
	RouterID     string    `gorm:"size:64;not null;index" json:"router_id"`
	ProviderID   uint      `gorm:"not null;default:0" json:"provider_id"`
	ProviderType string    `gorm:"size:64;not null" json:"provider_type"`
	ModelName    string    `gorm:"size:128;not null" json:"model_name"`
	EffortLevel  string    `gorm:"size:32;not null;default:'medium'" json:"effort_level"` // low | medium | high | xhigh
	SortOrder    int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (ModelRouterEntry) TableName() string {
	return "model_router_entries"
}

// ProviderConfigDTO exposes configured provider metadata without leaking raw API keys.
type ProviderConfigDTO struct {
	ID           uint   `json:"id"`
	ProviderType string `json:"provider_type"`
	Label        string `json:"label"`
	BaseURL      string `json:"base_url"`
	ModelName    string `json:"model_name"`
	IsActive     bool   `json:"is_active"`
	HasAPIKey    bool   `json:"has_api_key"`
}

// SaveProviderConfigRequest creates or updates a provider account without deactivating other accounts.
type SaveProviderConfigRequest struct {
	ID           uint   `json:"id"`
	ProviderType string `json:"provider_type" validate:"required"`
	Label        string `json:"label"`
	APIKey       string `json:"api_key"`
	BaseURL      string `json:"base_url"`
	ModelName    string `json:"model_name"`
	IsActive     bool   `json:"is_active"`
}

// CreateRouterRequest creates a new custom router.
type CreateRouterRequest struct {
	Name             string `json:"name" validate:"required"`
	SystemPrompt     string `json:"system_prompt"`
	FallbackMode     string `json:"fallback_mode"`
	FallbackRouterID string `json:"fallback_router_id"`
}

// UpdateRouterRequest updates an existing custom router's name, system prompt, or fallback strategy.
type UpdateRouterRequest struct {
	Name             string `json:"name" validate:"required"`
	SystemPrompt     string `json:"system_prompt"`
	FallbackMode     string `json:"fallback_mode"`
	FallbackRouterID string `json:"fallback_router_id"`
}

// RouterAIRequest provides current router fields to generate a name or improve its system prompt.
type RouterAIRequest struct {
	Name          string   `json:"name"`
	SystemPrompt  string   `json:"system_prompt"`
	Language      string   `json:"language"`
	ExistingNames []string `json:"existing_names"`
}

// RouterAIResponse returns an AI-generated router name or improved system prompt.
type RouterAIResponse struct {
	Name   string `json:"name,omitempty"`
	Prompt string `json:"prompt,omitempty"`
}

// AddRouterEntryRequest adds a prioritized model entry to a router.
type AddRouterEntryRequest struct {
	ProviderID   uint   `json:"provider_id"`
	ProviderType string `json:"provider_type" validate:"required"`
	ModelName    string `json:"model_name" validate:"required"`
	EffortLevel  string `json:"effort_level"`
}

// ReorderRouterEntriesRequest updates the priority order of models inside a router.
type ReorderRouterEntriesRequest struct {
	EntryIDs []string `json:"entry_ids"`
}

// OrchestratorSettingDTO configures which active provider account + model acts as the top-level Orchestrator.
type OrchestratorSettingDTO struct {
	ProviderID   uint   `json:"provider_id"`
	ProviderType string `json:"provider_type"`
	ModelName    string `json:"model_name"`
	EffortLevel  string `json:"effort_level"`
}
