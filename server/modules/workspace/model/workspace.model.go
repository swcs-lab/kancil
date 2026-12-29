package model

import "time"

// Project persists registered workspace project folders with a UUIDv7 primary key in master.db.
type Project struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	Path      string    `gorm:"uniqueIndex;size:512;not null" json:"path"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (Project) TableName() string {
	return "projects"
}

// RegisterProjectRequest registers a local project folder by path.
type RegisterProjectRequest struct {
	Path string `json:"path" validate:"required"`
	Name string `json:"name"`
}

// WorkspaceTab persists open header tabs (file tabs and registered chat tabs) and their drag-and-drop sort order in master.db.
// project_id == nil indicates a "no folder" / "no project" tab.
type WorkspaceTab struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	ProjectID *string   `gorm:"size:64;index" json:"project_id"`
	Kind      string    `gorm:"size:32;not null" json:"kind"` // chat | code | image | markdown
	Title     string    `gorm:"size:255;not null" json:"title"`
	FilePath  string    `gorm:"size:512;not null;default:''" json:"file_path"`
	SessionID string    `gorm:"size:64;not null;default:''" json:"session_id"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	IsActive  bool      `gorm:"not null;default:false" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (WorkspaceTab) TableName() string {
	return "workspace_tabs"
}

// UpsertTabRequest creates or updates a workspace header tab.
type UpsertTabRequest struct {
	ID        string  `json:"id" validate:"required"`
	ProjectID *string `json:"project_id"`
	Kind      string  `json:"kind" validate:"required"`
	Title     string  `json:"title" validate:"required"`
	FilePath  string  `json:"file_path"`
	SessionID string  `json:"session_id"`
	SortOrder int     `json:"sort_order"`
	IsActive  bool    `json:"is_active"`
}

// ReorderTabsRequest updates sort_order and active tab for a project_id scope.
type ReorderTabsRequest struct {
	ProjectID   *string            `json:"project_id"`
	TabIDs      []string           `json:"tab_ids"`
	ActiveTabID string             `json:"active_tab_id"`
	Tabs        []UpsertTabRequest `json:"tabs"`
}

// TreeEntryDTO represents a file or directory entry inside the workspace explorer.
type TreeEntryDTO struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Dir     string `json:"dir"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	Ignored bool   `json:"ignored"`
}

// BrowseDirDTO represents host directory listing for the project folder picker.
type BrowseDirDTO struct {
	Current string         `json:"current"`
	Parent  string         `json:"parent"`
	Home    string         `json:"home"`
	Entries []TreeEntryDTO `json:"entries"`
}

// FileContentDTO represents a read-only preview of a workspace file.
type FileContentDTO struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Size    int64  `json:"size"`
	Binary  bool   `json:"binary"`
}

// GitChangeDTO represents a single modified, added, deleted, or untracked file in git.
type GitChangeDTO struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Dir       string `json:"dir"`
	Status    string `json:"status"`
	Staged    bool   `json:"staged"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

// GitStatusDTO summarizes the workspace Git repository state.
type GitStatusDTO struct {
	IsRepo  bool           `json:"is_repo"`
	Branch  string         `json:"branch"`
	Ahead   int            `json:"ahead"`
	Behind  int            `json:"behind"`
	Changes []GitChangeDTO `json:"changes"`
}

// GitCommitRequest carries a commit message and optional target root from Source Control.
type GitCommitRequest struct {
	Root    string `json:"root"`
	Message string `json:"message" validate:"required"`
}

// GitGenerateMessageRequest carries an optional target root for AI commit message generation.
type GitGenerateMessageRequest struct {
	Root string `json:"root"`
}

// GitGenerateMessageResponse returns an AI-drafted commit message.
type GitGenerateMessageResponse struct {
	Message string `json:"message"`
}

// GitGraphCommitDTO represents one commit node in the Source Control Graph view.
type GitGraphCommitDTO struct {
	Hash         string   `json:"hash"`
	ShortHash    string   `json:"short_hash"`
	Parents      []string `json:"parents"`
	Author       string   `json:"author"`
	Email        string   `json:"email"`
	Date         string   `json:"date"`
	RelativeDate string   `json:"relative_date"`
	Subject      string   `json:"subject"`
	Refs         []string `json:"refs"`
	FilesChanged int      `json:"files_changed"`
	Additions    int      `json:"additions"`
	Deletions    int      `json:"deletions"`
}

// GitGraphDTO returns commit history for the Source Control Graph sub-tab.
type GitGraphDTO struct {
	IsRepo  bool                `json:"is_repo"`
	Commits []GitGraphCommitDTO `json:"commits"`
}

// PickFolderResultDTO carries the result of the native OS folder dialog.
type PickFolderResultDTO struct {
	Path        string `json:"path"`
	Cancelled   bool   `json:"cancelled"`
	Unsupported bool   `json:"unsupported"`
}

// SaveFileRequest writes updated text/code content to a workspace file.
type SaveFileRequest struct {
	Root    string `json:"root"`
	Path    string `json:"path" validate:"required"`
	Content string `json:"content"`
}

// CreateEntryRequest creates a new file or folder inside root.
type CreateEntryRequest struct {
	Root  string `json:"root"`
	Path  string `json:"path" validate:"required"`
	IsDir bool   `json:"is_dir"`
}

// RenameEntryRequest renames or moves a file or folder inside root.
type RenameEntryRequest struct {
	Root        string `json:"root"`
	Source      string `json:"source" validate:"required"`
	Destination string `json:"destination" validate:"required"`
}

// DiagnoseCodeRequest validates unsaved editor buffer content for syntax/compile errors.
type DiagnoseCodeRequest struct {
	Root     string `json:"root"`
	FilePath string `json:"file_path" validate:"required"`
	Content  string `json:"content"`
}

// CodeDiagnosticDTO represents a syntax or parse error diagnostic for CodeMirror lint markers.
type CodeDiagnosticDTO struct {
	Line      int    `json:"line"`
	Column    int    `json:"column"`
	EndColumn int    `json:"end_column"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
	Source    string `json:"source"`
}

// CompleteCodeRequest requests autocomplete items at the given 1-based cursor position.
type CompleteCodeRequest struct {
	Root     string `json:"root"`
	FilePath string `json:"file_path" validate:"required"`
	Content  string `json:"content"`
	Line     int    `json:"line" validate:"min=1"`
	Column   int    `json:"column" validate:"min=1"`
}

// CompletionItemDTO represents a single CodeMirror completion suggestion.
type CompletionItemDTO struct {
	Label  string `json:"label"`
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"`
}

// HoverCodeRequest requests signature and documentation at the hovered cursor position.
type HoverCodeRequest struct {
	Root     string `json:"root"`
	FilePath string `json:"file_path" validate:"required"`
	Content  string `json:"content"`
	Line     int    `json:"line" validate:"min=1"`
	Column   int    `json:"column" validate:"min=1"`
}

// HoverInfoDTO carries symbol signature and documentation shown in the hover tooltip.
type HoverInfoDTO struct {
	Symbol        string `json:"symbol"`
	Signature     string `json:"signature"`
	Documentation string `json:"documentation"`
	Kind          string `json:"kind"`
	Source        string `json:"source"`
}
