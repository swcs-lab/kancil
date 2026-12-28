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

// GitCommitRequest carries a commit message from the Source Control panel.
type GitCommitRequest struct {
	Message string `json:"message" validate:"required"`
}

// GitGenerateMessageResponse returns an AI-drafted commit message.
type GitGenerateMessageResponse struct {
	Message string `json:"message"`
}
