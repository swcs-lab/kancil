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
	"kancil/server/core/realtime"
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

// RootName returns the folder basename for the given root (or default workspace root).
func (s *Service) RootName(root ...string) string {
	target := s.rootDir
	if len(root) > 0 && strings.TrimSpace(root[0]) != "" {
		if resolved, err := s.resolveRoot(root[0]); err == nil {
			target = resolved
		}
	}
	base := filepath.Base(target)
	if base == "" || base == "." || base == "/" {
		return "workspace"
	}
	return base
}

func (s *Service) resolveRoot(explicitRoot string) (string, error) {
	trimmed := strings.TrimSpace(explicitRoot)
	if trimmed == "" {
		return s.rootDir, nil
	}
	if strings.HasPrefix(trimmed, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			trimmed = filepath.Join(home, strings.TrimPrefix(trimmed, "~"))
		}
	}
	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("selected path is not a directory")
	}
	return abs, nil
}

func resolveSafePath(root, relPath string) (string, string, error) {
	cleaned := path.Clean("/" + filepath.ToSlash(strings.TrimSpace(relPath)))
	trimmed := strings.TrimPrefix(cleaned, "/")
	target := root
	if trimmed != "" {
		target = filepath.Join(root, filepath.FromSlash(trimmed))
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", "", err
	}
	if absTarget != root && !strings.HasPrefix(absTarget, root+string(filepath.Separator)) {
		return "", "", errors.New("path escapes workspace root")
	}
	return absTarget, trimmed, nil
}

// BrowseDirs lists subdirectories on the host machine for the project folder picker modal.
func (s *Service) BrowseDirs(dirPath string) (model.BrowseDirDTO, error) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		home = s.rootDir
	}

	target := strings.TrimSpace(dirPath)
	if target == "" {
		target = s.rootDir
	}
	absTarget, err := s.resolveRoot(target)
	if err != nil {
		absTarget = home
	}

	entries, err := os.ReadDir(absTarget)
	if err != nil {
		return model.BrowseDirDTO{}, err
	}

	dirs := make([]model.TreeEntryDTO, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || name == "node_modules" {
			continue
		}
		dirs = append(dirs, model.TreeEntryDTO{
			Name:  name,
			Path:  filepath.Join(absTarget, name),
			Dir:   absTarget,
			IsDir: true,
		})
	}
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})

	parent := filepath.Dir(absTarget)
	if parent == absTarget {
		parent = ""
	}
	return model.BrowseDirDTO{
		Current: absTarget,
		Parent:  parent,
		Home:    home,
		Entries: dirs,
	}, nil
}

// ListTree lists entries inside a workspace directory (directories first, then files alphabetically).
func (s *Service) ListTree(root, relPath string) ([]model.TreeEntryDTO, error) {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return nil, err
	}
	absDir, cleanRel, err := resolveSafePath(baseRoot, relPath)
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
func (s *Service) ReadFile(root, relPath string) (model.FileContentDTO, error) {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return model.FileContentDTO{}, err
	}
	absFile, cleanRel, err := resolveSafePath(baseRoot, relPath)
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

// ResolveFilePath validates and returns the absolute path of a file inside root for raw streaming (e.g. images).
func (s *Service) ResolveFilePath(root, relPath string) (string, error) {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return "", err
	}
	absFile, cleanRel, err := resolveSafePath(baseRoot, relPath)
	if err != nil {
		return "", err
	}
	if cleanRel == "" {
		return "", errors.New("file path is required")
	}
	info, err := os.Stat(absFile)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", errors.New("path is a directory")
	}
	return absFile, nil
}

// SaveFile writes text content back to an existing or new file inside root.
func (s *Service) SaveFile(root, relPath, content string) error {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return err
	}
	absFile, cleanRel, err := resolveSafePath(baseRoot, relPath)
	if err != nil {
		return err
	}
	if cleanRel == "" {
		return errors.New("file path is required")
	}
	if err := os.WriteFile(absFile, []byte(content), 0o600); err != nil {
		return err
	}
	realtime.NotifyWorkspaceChanged(baseRoot)
	return nil
}

// CreateEntry creates a new file or directory inside root.
func (s *Service) CreateEntry(root, relPath string, isDir bool) error {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return err
	}
	absTarget, cleanRel, err := resolveSafePath(baseRoot, relPath)
	if err != nil {
		return err
	}
	if cleanRel == "" {
		return errors.New("path is required")
	}
	if isDir {
		if err := os.MkdirAll(absTarget, 0o755); err != nil {
			return err
		}
		realtime.NotifyWorkspaceChanged(baseRoot)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(absTarget), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(absTarget); err == nil {
		return errors.New("file already exists")
	}
	if err := os.WriteFile(absTarget, []byte(""), 0o600); err != nil {
		return err
	}
	realtime.NotifyWorkspaceChanged(baseRoot)
	return nil
}

// RenameOrMoveEntry renames or moves a file/folder inside root.
func (s *Service) RenameOrMoveEntry(root, sourceRel, destRel string) error {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return err
	}
	absSrc, cleanSrc, err := resolveSafePath(baseRoot, sourceRel)
	if err != nil || cleanSrc == "" {
		return errors.New("valid source path is required")
	}
	absDst, cleanDst, err := resolveSafePath(baseRoot, destRel)
	if err != nil || cleanDst == "" {
		return errors.New("valid destination path is required")
	}
	if err := os.MkdirAll(filepath.Dir(absDst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(absSrc, absDst); err != nil {
		return err
	}
	realtime.NotifyWorkspaceChanged(baseRoot)
	return nil
}

// DeleteEntry removes a file or directory inside root.
func (s *Service) DeleteEntry(root, relPath string) error {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return err
	}
	absTarget, cleanRel, err := resolveSafePath(baseRoot, relPath)
	if err != nil || cleanRel == "" {
		return errors.New("cannot delete project root")
	}
	if err := os.RemoveAll(absTarget); err != nil {
		return err
	}
	realtime.NotifyWorkspaceChanged(baseRoot)
	return nil
}

// GitStatus returns branch, ahead/behind, and changed file stats for the selected root.
func (s *Service) GitStatus(ctx context.Context, root string) (model.GitStatusDTO, error) {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return model.GitStatusDTO{IsRepo: false, Changes: []model.GitChangeDTO{}}, nil
	}
	if _, err := os.Stat(filepath.Join(baseRoot, ".git")); err != nil {
		return model.GitStatusDTO{IsRepo: false, Changes: []model.GitChangeDTO{}}, nil
	}

	statusOut, err := s.runGit(ctx, baseRoot, "status", "--porcelain=v1", "-b")
	if err != nil {
		return model.GitStatusDTO{IsRepo: false, Changes: []model.GitChangeDTO{}}, nil
	}

	unstagedStats, _ := s.runGit(ctx, baseRoot, "diff", "--numstat")
	stagedStats, _ := s.runGit(ctx, baseRoot, "diff", "--cached", "--numstat")

	numstatMap := ParseNumstat(unstagedStats)
	for k, v := range ParseNumstat(stagedStats) {
		prev := numstatMap[k]
		numstatMap[k] = [2]int{prev[0] + v[0], prev[1] + v[1]}
	}

	dto := ParsePorcelainStatus(statusOut, numstatMap)
	dto.IsRepo = true
	return dto, nil
}

// GitGraph returns recent commit history with parent hashes and diff stats for the Graph sub-tab.
func (s *Service) GitGraph(ctx context.Context, root string) (model.GitGraphDTO, error) {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return model.GitGraphDTO{IsRepo: false, Commits: []model.GitGraphCommitDTO{}}, nil
	}
	if _, err := os.Stat(filepath.Join(baseRoot, ".git")); err != nil {
		return model.GitGraphDTO{IsRepo: false, Commits: []model.GitGraphCommitDTO{}}, nil
	}

	raw, err := s.runGit(
		ctx,
		baseRoot,
		"log",
		"-n", "40",
		"--date-order",
		"--shortstat",
		"--format=__KANCIL_COMMIT__%H|%h|%P|%an|%ae|%ad|%ar|%D|%s",
		"--date=format:%b %d, %Y at %I:%M %p",
	)
	if err != nil {
		return model.GitGraphDTO{IsRepo: false}, nil
	}

	return model.GitGraphDTO{
		IsRepo:  true,
		Commits: ParseGitGraphLog(raw),
	}, nil
}

// CommitChanges stages all changes under root and commits them with the given message.
func (s *Service) CommitChanges(ctx context.Context, root, message string) (model.GitStatusDTO, error) {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return model.GitStatusDTO{}, err
	}
	msg := strings.TrimSpace(message)
	if msg == "" {
		return model.GitStatusDTO{}, errors.New("commit message is required")
	}
	if _, err := s.runGit(ctx, baseRoot, "add", "-A"); err != nil {
		return model.GitStatusDTO{}, fmt.Errorf("git add: %w", err)
	}
	if _, err := s.runGit(ctx, baseRoot, "commit", "-m", msg); err != nil {
		return model.GitStatusDTO{}, fmt.Errorf("git commit: %w", err)
	}
	return s.GitStatus(ctx, baseRoot)
}

// GenerateCommitMessage drafts a concise commit message from current git changes using the active LLM.
func (s *Service) GenerateCommitMessage(ctx context.Context, root string) (string, error) {
	baseRoot, err := s.resolveRoot(root)
	if err != nil {
		return "", err
	}
	shortOut, err := s.runGit(ctx, baseRoot, "status", "--short")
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

func (s *Service) runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// ParseGitGraphLog parses formatted `git log --shortstat` output into GitGraphCommitDTO slices.
func ParseGitGraphLog(raw string) []model.GitGraphCommitDTO {
	commits := []model.GitGraphCommitDTO{}
	const prefix = "__KANCIL_COMMIT__"
	for _, rawLine := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, prefix) {
			payload := strings.TrimPrefix(line, prefix)
			parts := strings.SplitN(payload, "|", 9)
			if len(parts) < 9 {
				continue
			}
			var parents []string
			if pStr := strings.TrimSpace(parts[2]); pStr != "" {
				parents = strings.Fields(pStr)
			}
			var refs []string
			if rStr := strings.TrimSpace(parts[7]); rStr != "" {
				for _, r := range strings.Split(rStr, ",") {
					trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(r), "HEAD -> "))
					if trimmed != "" {
						refs = append(refs, trimmed)
					}
				}
			}
			commits = append(commits, model.GitGraphCommitDTO{
				Hash:         parts[0],
				ShortHash:    parts[1],
				Parents:      parents,
				Author:       parts[3],
				Email:        parts[4],
				Date:         parts[5],
				RelativeDate: parts[6],
				Refs:         refs,
				Subject:      parts[8],
			})
			continue
		}

		// Parse shortstat line (e.g. "2 files changed, 157 insertions(+), 253 deletions(-)")
		if len(commits) > 0 && strings.Contains(line, "changed") {
			last := &commits[len(commits)-1]
			for _, seg := range strings.Split(line, ",") {
				seg = strings.TrimSpace(seg)
				fields := strings.Fields(seg)
				if len(fields) == 0 {
					continue
				}
				n, _ := strconv.Atoi(fields[0])
				switch {
				case strings.Contains(seg, "file"):
					last.FilesChanged = n
				case strings.Contains(seg, "insertion"):
					last.Additions = n
				case strings.Contains(seg, "deletion"):
					last.Deletions = n
				}
			}
		}
	}
	return commits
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
