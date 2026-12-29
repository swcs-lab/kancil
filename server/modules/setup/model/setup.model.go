package model

import "time"

// AIProvider stores configured LLM providers.
type AIProvider struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ProviderType string    `gorm:"size:64;not null" json:"provider_type"`
	Label        string    `gorm:"size:128;not null" json:"label"`
	APIKey       string    `gorm:"type:text" json:"-"`
	BaseURL      string    `gorm:"size:512" json:"base_url"`
	ModelName    string    `gorm:"size:128" json:"model_name"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (AIProvider) TableName() string {
	return "ai_providers"
}

// AgentCustomization stores imported skills, workflows, and rules.
type AgentCustomization struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Kind      string    `gorm:"size:32;not null" json:"kind"` // skill | workflow | rule
	Name      string    `gorm:"size:255;not null" json:"name"`
	Filename  string    `gorm:"size:512;not null" json:"filename"`
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (AgentCustomization) TableName() string {
	return "agent_customizations"
}

// Skill stores organized skill packages persisted in ./storage/skills and indexed in vector.db.
type Skill struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Slug            string    `gorm:"size:128;uniqueIndex;not null" json:"slug"`
	Name            string    `gorm:"size:255;not null" json:"name"`
	Description     string    `gorm:"type:text" json:"description"`
	Category        string    `gorm:"size:64" json:"category"`
	Tags            string    `gorm:"size:512" json:"tags"`
	StoragePath     string    `gorm:"size:512;not null" json:"storage_path"`
	EntryFile       string    `gorm:"size:512;not null" json:"entry_file"`
	FileCount       int       `gorm:"not null;default:1" json:"file_count"`
	VectorNamespace string    `gorm:"size:64;not null;default:'skills'" json:"vector_namespace"`
	VectorSourceID  string    `gorm:"size:128;not null" json:"vector_source_id"`
	VectorDim       int       `gorm:"not null;default:0" json:"vector_dim"`
	VectorModelID   string    `gorm:"size:256" json:"vector_model_id"`
	VectorSynced    bool      `gorm:"not null;default:false" json:"vector_synced"`
	Enabled         bool      `gorm:"not null;default:true" json:"enabled"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (Skill) TableName() string {
	return "skills"
}

// ProviderSummaryDTO exposes active provider info without leaking API secrets.
type ProviderSummaryDTO struct {
	ProviderType string `json:"provider_type"`
	Label        string `json:"label"`
	ModelName    string `json:"model_name"`
	BaseURL      string `json:"base_url,omitempty"`
	HasAPIKey    bool   `json:"has_api_key"`
}

// ImportedItemDTO represents a parsed skill, workflow, or rule markdown package.
type ImportedItemDTO struct {
	Kind         string   `json:"kind"`
	Slug         string   `json:"slug,omitempty"`
	Name         string   `json:"name"`
	Description  string   `json:"description,omitempty"`
	Category     string   `json:"category,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	Filename     string   `json:"filename"`
	StoragePath  string   `json:"storage_path,omitempty"`
	FileCount    int      `json:"file_count,omitempty"`
	VectorSynced bool     `json:"vector_synced,omitempty"`
	Enabled      bool     `json:"enabled"`
	Content      string   `json:"content"`
}

// ExploreSkillDTO represents a skill returned from skills.sh search.
type ExploreSkillDTO struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	SkillID   string `json:"skill_id"`
	Name      string `json:"name"`
	Installs  int    `json:"installs"`
	Slug      string `json:"slug"`
	Installed bool   `json:"installed"`
}

// InstallRemoteSkillRequest installs a skill from skills.sh into ./storage/skills.
type InstallRemoteSkillRequest struct {
	Source  string `json:"source" validate:"required"`
	SkillID string `json:"skill_id" validate:"required"`
	Name    string `json:"name"`
}

// ToggleSkillRequest enables or disables an installed skill.
type ToggleSkillRequest struct {
	Enabled bool `json:"enabled"`
}

// SetupStatusDTO represents the current onboarding and lock status.
type SetupStatusDTO struct {
	Initialized        bool                `json:"initialized"`
	OnboardingStep     int                 `json:"onboarding_step"`
	PasswordRequired   bool                `json:"password_required"`
	ActiveProvider     *ProviderSummaryDTO `json:"active_provider,omitempty"`
	PersonaName        string              `json:"persona_name,omitempty"`
	PersonaPrompt      string              `json:"persona_prompt,omitempty"`
	DefaultLanguage    string              `json:"default_language,omitempty"`
	EmbeddingModelID   string              `json:"embedding_model_id,omitempty"`
	EmbeddingVectorDim int                 `json:"embedding_vector_dim,omitempty"`
	ImportedCount      int64               `json:"imported_count"`
	ImportedItems      []ImportedItemDTO   `json:"imported_items,omitempty"`
	EmbeddingReady     bool                `json:"embedding_ready"`
	Summary            string              `json:"summary,omitempty"`
}

// EmbeddingStatusDTO describes the local offline ONNX embedding model state.
type EmbeddingStatusDTO struct {
	Ready      bool   `json:"ready"`
	ModelID    string `json:"model_id"`
	ModelPath  string `json:"model_path"`
	Dimensions int    `json:"dimensions"`
}

// TestConnectionRequest carries provider credentials and selected model for a short prompt test.
type TestConnectionRequest struct {
	ProviderType string `json:"provider_type" validate:"required"`
	APIKey       string `json:"api_key"`
	BaseURL      string `json:"base_url"`
	ModelName    string `json:"model_name"`
}

// PersonaAIRequest carries provider context and draft persona fields for AI generation/refinement.
type PersonaAIRequest struct {
	ProviderType  string `json:"provider_type"`
	APIKey        string `json:"api_key"`
	BaseURL       string `json:"base_url"`
	ModelName     string `json:"model_name"`
	Language      string `json:"language"`
	PersonaName   string `json:"persona_name"`
	PersonaPrompt string `json:"persona_prompt"`
}

// PersonaAIResponse returns the AI-generated persona name or improved system prompt.
type PersonaAIResponse struct {
	Name   string `json:"name,omitempty"`
	Prompt string `json:"prompt,omitempty"`
}

// GenerateSummaryRequest holds onboarding selections to summarize with AI.
type GenerateSummaryRequest struct {
	ProviderType       string            `json:"provider_type" validate:"required"`
	ProviderLabel      string            `json:"provider_label"`
	APIKey             string            `json:"api_key"`
	BaseURL            string            `json:"base_url"`
	ModelName          string            `json:"model_name"`
	PersonaName        string            `json:"persona_name"`
	PersonaPrompt      string            `json:"persona_prompt"`
	Language           string            `json:"language"`
	EmbeddingModelID   string            `json:"embedding_model_id"`
	EmbeddingVectorDim int               `json:"embedding_vector_dim"`
	ImportedItems      []ImportedItemDTO `json:"imported_items"`
	PasswordEnabled    bool              `json:"password_enabled"`
}

// GenerateSummaryResponse returns the generated summary and whether live AI was used.
type GenerateSummaryResponse struct {
	Summary     string `json:"summary"`
	GeneratedBy string `json:"generated_by"` // "ai" | "fallback"
	Warning     string `json:"warning,omitempty"`
}

// CompleteSetupRequest persists all onboarding configuration into SQLite.
type CompleteSetupRequest struct {
	ProviderType    string            `json:"provider_type" validate:"required"`
	ProviderLabel   string            `json:"provider_label"`
	APIKey          string            `json:"api_key"`
	BaseURL         string            `json:"base_url"`
	ModelName       string            `json:"model_name"`
	PersonaName     string            `json:"persona_name"`
	PersonaPrompt   string            `json:"persona_prompt"`
	Language           string            `json:"language"`
	EmbeddingModelID   string            `json:"embedding_model_id"`
	EmbeddingVectorDim int               `json:"embedding_vector_dim"`
	ImportedItems      []ImportedItemDTO `json:"imported_items"`
	PasswordEnabled    bool              `json:"password_enabled"`
	NewPassword        string            `json:"new_password"`
	ConfirmPassword    string            `json:"confirm_password"`
	Summary            string            `json:"summary"`
}

// SaveProgressRequest persists partial onboarding progress & field values to SQLite settings.
type SaveProgressRequest struct {
	Step               int               `json:"step"`
	Language           string            `json:"language"`
	ProviderType       string            `json:"provider_type"`
	ProviderLabel      string            `json:"provider_label"`
	APIKey             string            `json:"api_key"`
	BaseURL            string            `json:"base_url"`
	ModelName          string            `json:"model_name"`
	EmbeddingModelID   string            `json:"embedding_model_id"`
	EmbeddingVectorDim int               `json:"embedding_vector_dim"`
	PersonaName        string            `json:"persona_name"`
	PersonaPrompt      string            `json:"persona_prompt"`
	ImportedItems      []ImportedItemDTO `json:"imported_items"`
	SyncImports        bool              `json:"sync_imports"`
	PasswordEnabled    bool              `json:"password_enabled"`
	NewPassword        string            `json:"new_password"`
	ConfirmPassword    string            `json:"confirm_password"`
}

// UnlockRequest carries the access password to unlock a protected instance.
type UnlockRequest struct {
	Password string `json:"password" validate:"required"`
}
