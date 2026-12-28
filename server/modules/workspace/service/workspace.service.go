package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"

	"kancil/server/core/agent"
	setupModel "kancil/server/modules/setup/model"
	"kancil/server/modules/workspace/model"
)

const maxPreviewBytes = 256 * 1024

// Service provides sandboxed workspace file browsing and Git Source Control operations.
type Service struct {
	db      *gorm.DB
	rootDir string
}

// New creates a workspace Service rooted at the current working directory.
func New(db *gorm.DB) *Service {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	abs, err := filepath.Abs(wd)
	if err != nil {
		abs = wd
	}
	return &Service{
		db:      db,
		rootDir: abs,
	}
}

// NewWithRoot creates a workspace Service rooted at an explicit directory (primarily for tests).
func NewWithRoot(db *gorm.DB, rootDir string) *Service {
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		abs = rootDir
	}
	return &Service{
		db:      db,
		rootDir: abs,
	}
}

// RootName returns the workspace root folder basename.
func (s *Service) RootName() string {
	base := filepath.Base(s.rootDir)
	if base == "" || base == "." || base == "/" {
		return "workspace"
	}
	return base
}

func (s *Service) resolveSafePath(relPath string) (string, string, error) {
	cleaned := path.Clean("/" + filepath.ToSlash(strings.TrimSpace(relPath)))
	trimmed := strings.TrimPrefix(cleaned, "/")
	target := s.rootDir
	if trimmed != "" {
		target = filepath.Join(s.rootDir, filepath.FromSlash(trimmed))
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", "", err
	}
	if absTarget != s.rootDir && !strings.HasPrefix(absTarget, s.rootDir+string(filepath.Separator)) {
		return "", "", errors.New("path escapes workspace root")
	}
	return absTarget, trimmed, nil
}

// ListTree lists entries inside a workspace directory (directories first, then files alphabetically).
func (s *Service) ListTree(relPath string) ([]model.TreeEntryDTO, error) {
	absDir, cleanRel, err := s.resolveSafePath(relPath)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil, err
	}

	out := make([]model.TreeEntryDTO, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if name == ".git" || name == ".DS_Store" {
			continue
		}
		entryRel := name
		if cleanRel != "" {
			entryRel = cleanRel + "/" + name
		}
		var size int64
		if !entry.IsDir() {
			if info, infoErr := entry.Info(); infoErr == nil {
				size = info.Size()
			}
		}
		ignored := entry.IsDir() && (name == "node_modules" || name == "bin" || name == ".air")
		out = append(out, model.TreeEntryDTO{
			Name:    name,
			Path:    entryRel,
			Dir:     cleanRel,
			IsDir:   entry.IsDir(),
			Size:    size,
			Ignored: ignored,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// ReadFile reads a text file inside the workspace (capped at maxPreviewBytes).
func (s *Service) ReadFile(relPath string) (model.FileContentDTO, error) {
	absFile, cleanRel, err := s.resolveSafePath(relPath)
	if err != nil {
		return model.FileContentDTO{}, err
	}
	if cleanRel == "" {
		return model.FileContentDTO{}, errors.New("file path is required")
	}

	info, err := os.Stat(absFile)
	if err != nil {
		return model.FileContentDTO{}, err
	}
	if info.IsDir() {
		return model.FileContentDTO{}, errors.New("path is a directory")
	}

	raw, err := os.ReadFile(absFile)
	if err != nil {
		return model.FileContentDTO{}, err
	}

	isBinary := bytes.IndexByte(raw, 0) >= 0 || !utf8.Valid(raw)
	content := ""
	if !isBinary {
		if len(raw) > maxPreviewBytes {
			raw = raw[:maxPreviewBytes]
		}
		content = string(raw)
	}

	return model.FileContentDTO{
		Path:    cleanRel,
		Name:    filepath.Base(absFile),
		Content: content,
		Size:    info.Size(),
		Binary:  isBinary,
	}, nil
}

// GitStatus returns branch, ahead/behind, and changed file stats for the workspace.
func (s *Service) GitStatus(ctx context.Context) (model.GitStatusDTO, error) {
	if _, err := os.Stat(filepath.Join(s.rootDir, ".git")); err != nil {
		return model.GitStatusDTO{IsRepo: false}, nil
	}

	statusOut, err := s.runGit(ctx, "status", "--porcelain=v1", "-b")
	if err != nil {
		return model.GitStatusDTO{IsRepo: false}, nil
	}

	unstagedStats, _ := s.runGit(ctx, "diff", "--numstat")
	stagedStats, _ := s.runGit(ctx, "diff", "--cached", "--numstat")

	numstatMap := ParseNumstat(unstagedStats)
	for k, v := range ParseNumstat(stagedStats) {
		prev := numstatMap[k]
		numstatMap[k] = [2]int{prev[0] + v[0], prev[1] + v[1]}
	}

	dto := ParsePorcelainStatus(statusOut, numstatMap)
	dto.IsRepo = true
	return dto, nil
}

// CommitChanges stages all workspace changes and commits them with the given message.
func (s *Service) CommitChanges(ctx context.Context, message string) (model.GitStatusDTO, error) {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return model.GitStatusDTO{}, errors.New("commit message is required")
	}
	if _, err := s.runGit(ctx, "add", "-A"); err != nil {
		return model.GitStatusDTO{}, fmt.Errorf("git add: %w", err)
	}
	if _, err := s.runGit(ctx, "commit", "-m", msg); err != nil {
		return model.GitStatusDTO{}, fmt.Errorf("git commit: %w", err)
	}
	return s.GitStatus(ctx)
}

// GenerateCommitMessage drafts a concise commit message from current git changes using the active LLM.
func (s *Service) GenerateCommitMessage(ctx context.Context) (string, error) {
	shortOut, err := s.runGit(ctx, "status", "--short")
	if err != nil {
		return "", err
	}
	shortOut = strings.TrimSpace(shortOut)
	if shortOut == "" {
		return "", errors.New("no changes to summarize")
	}

	fallback := buildFallbackCommitMsg(shortOut)
	if s.db == nil {
		return fallback, nil
	}

	var provider setupModel.AIProvider
	if err := s.db.WithContext(ctx).Where("is_active = ?", true).Order("id desc").First(&provider).Error; err != nil {
		return fallback, nil
	}
	if strings.TrimSpace(provider.ModelName) == "" {
		return fallback, nil
	}

	llmCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	llm, err := agent.NewLLM(llmCtx, agent.ProviderConfig{
		ProviderType: provider.ProviderType,
		APIKey:       provider.APIKey,
		BaseURL:      provider.BaseURL,
		ModelName:    provider.ModelName,
	})
	if err != nil {
		return fallback, nil
	}

	if len(shortOut) > 1500 {
		shortOut = shortOut[:1500]
	}
	prompt := fmt.Sprintf(
		"Write ONE concise Conventional Commit subject line (max 72 chars, e.g. feat(ui): ...) for these git changes. Reply ONLY with the single commit subject line:\n\n%s",
		shortOut,
	)
	reply, err := llms.GenerateFromSinglePrompt(
		llmCtx,
		llm,
		prompt,
		llms.WithThinkingEffort(llms.ThinkingEffortLow),
		llms.WithReturnThinking(false),
		llms.WithMaxTokens(128),
	)
	if err != nil {
		return fallback, nil
	}
	firstLine := strings.TrimSpace(strings.Split(strings.TrimSpace(reply), "\n")[0])
	firstLine = strings.Trim(firstLine, "\"'`")
	if firstLine == "" {
		return fallback, nil
	}
	return firstLine, nil
}

func (s *Service) runGit(ctx context.Context, args ...string) (string, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "git", args...)
	cmd.Dir = s.rootDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// ParseNumstat parses `git diff --numstat` output into [additions, deletions] per path.
func ParseNumstat(raw string) map[string][2]int {
	res := make(map[string][2]int)
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) < 3 {
			continue
		}
		add, _ := strconv.Atoi(strings.TrimSpace(fields[0]))
		del, _ := strconv.Atoi(strings.TrimSpace(fields[1]))
		p := strings.TrimSpace(fields[len(fields)-1])
		if p != "" {
			res[p] = [2]int{add, del}
		}
	}
	return res
}

// ParsePorcelainStatus parses `git status --porcelain=v1 -b` into a GitStatusDTO.
func ParsePorcelainStatus(raw string, numstat map[string][2]int) model.GitStatusDTO {
	dto := model.GitStatusDTO{
		Branch:  "main",
		Changes: []model.GitChangeDTO{},
	}

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(line, "## ") {
			header := strings.TrimPrefix(line, "## ")
			if idx := strings.Index(header, "..."); idx != -1 {
				dto.Branch = strings.TrimSpace(header[:idx])
			} else if idx := strings.Index(header, " "); idx != -1 {
				dto.Branch = strings.TrimSpace(header[:idx])
			} else {
				dto.Branch = strings.TrimSpace(header)
			}
			if aIdx := strings.Index(header, "ahead "); aIdx != -1 {
				rest := header[aIdx+len("ahead "):]
				end := strings.IndexAny(rest, ",]")
				if end > 0 {
					dto.Ahead, _ = strconv.Atoi(strings.TrimSpace(rest[:end]))
				}
			}
			if bIdx := strings.Index(header, "behind "); bIdx != -1 {
				rest := header[bIdx+len("behind "):]
				end := strings.IndexAny(rest, ",]")
				if end > 0 {
					dto.Behind, _ = strconv.Atoi(strings.TrimSpace(rest[:end]))
				}
			}
			continue
		}

		if len(line) < 4 {
			continue
		}
		xy := line[:2]
		filePath := strings.TrimSpace(line[3:])
		if idx := strings.Index(filePath, " -> "); idx != -1 {
			filePath = strings.TrimSpace(filePath[idx+4:])
		}
		filePath = strings.Trim(filePath, `"`)
		status := "M"
		switch {
		case xy == "??":
			status = "U"
		case strings.Contains(xy, "A"):
			status = "A"
		case strings.Contains(xy, "D"):
			status = "D"
		case strings.Contains(xy, "R"):
			status = "R"
		}
		dir := path.Dir(filePath)
		if dir == "." {
			dir = ""
		}
		stats := numstat[filePath]
		dto.Changes = append(dto.Changes, model.GitChangeDTO{
			Path:      filePath,
			Name:      path.Base(filePath),
			Dir:       dir,
			Status:    status,
			Staged:    xy[0] != ' ' && xy[0] != '?',
			Additions: stats[0],
			Deletions: stats[1],
		})
	}
	return dto
}

func buildFallbackCommitMsg(shortOut string) string {
	lines := strings.Split(shortOut, "\n")
	if len(lines) == 1 {
		fields := strings.Fields(lines[0])
		if len(fields) >= 2 {
			return fmt.Sprintf("chore: update %s", path.Base(fields[len(fields)-1]))
		}
	}
	return fmt.Sprintf("chore: update %d workspace files", len(lines))
}
