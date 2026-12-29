package model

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
