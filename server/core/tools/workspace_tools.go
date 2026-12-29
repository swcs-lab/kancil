package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tmc/langchaingo/llms"
)

// WorkspaceToolExecutor executes a sandboxed project tool and returns a string output for the LLM.
type WorkspaceToolExecutor func(ctx context.Context, argsJSON string) (string, error)

// BuildWorkspaceTools creates LangChainGo tool definitions and executors strictly sandboxed to projectRoot.
func BuildWorkspaceTools(projectRoot string) ([]llms.Tool, map[string]WorkspaceToolExecutor) {
	absRoot, err := filepath.Abs(strings.TrimSpace(projectRoot))
	if err != nil || absRoot == "" {
		return nil, nil
	}

	defs := []llms.Tool{
		makeTool("list_files", "List files and subdirectories inside the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "Relative directory path (empty for project root)."},
			},
		}),
		makeTool("read_file", "Read the text contents of a file inside the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":       map[string]any{"type": "string", "description": "Relative file path inside the project."},
				"start_line": map[string]any{"type": "integer", "description": "Optional 1-indexed start line."},
				"end_line":   map[string]any{"type": "integer", "description": "Optional 1-indexed end line."},
			},
			"required": []string{"path"},
		}),
		makeTool("write_file", "Create or overwrite a file inside the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":    map[string]any{"type": "string", "description": "Relative file path."},
				"content": map[string]any{"type": "string", "description": "Full text content to write."},
			},
			"required": []string{"path", "content"},
		}),
		makeTool("edit_file", "Replace a specific target text snippet in an existing file inside the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":        map[string]any{"type": "string", "description": "Relative file path."},
				"target":      map[string]any{"type": "string", "description": "Exact existing text to replace."},
				"replacement": map[string]any{"type": "string", "description": "Replacement text."},
			},
			"required": []string{"path", "target", "replacement"},
		}),
		makeTool("delete_path", "Delete a file or directory inside the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "Relative file or directory path to delete."},
			},
			"required": []string{"path"},
		}),
		makeTool("rename_or_move", "Rename or move a file or directory within the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"source":      map[string]any{"type": "string", "description": "Current relative path."},
				"destination": map[string]any{"type": "string", "description": "New relative path."},
			},
			"required": []string{"source", "destination"},
		}),
		makeTool("create_folder", "Create a directory (including nested parents) inside the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "Relative directory path to create."},
			},
			"required": []string{"path"},
		}),
		makeTool("search_files", "Search for text or filenames inside the active project folder.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Substring to search for in file paths or contents."},
			},
			"required": []string{"query"},
		}),
	}

	executors := map[string]WorkspaceToolExecutor{
		"list_files":     func(_ context.Context, args string) (string, error) { return execListFiles(absRoot, args) },
		"read_file":      func(_ context.Context, args string) (string, error) { return execReadFile(absRoot, args) },
		"write_file":     func(_ context.Context, args string) (string, error) { return execWriteFile(absRoot, args) },
		"edit_file":      func(_ context.Context, args string) (string, error) { return execEditFile(absRoot, args) },
		"delete_path":    func(_ context.Context, args string) (string, error) { return execDeletePath(absRoot, args) },
		"rename_or_move": func(_ context.Context, args string) (string, error) { return execRenameOrMove(absRoot, args) },
		"create_folder":  func(_ context.Context, args string) (string, error) { return execCreateFolder(absRoot, args) },
		"search_files":   func(_ context.Context, args string) (string, error) { return execSearchFiles(absRoot, args) },
	}

	return defs, executors
}

func makeTool(name, description string, params map[string]any) llms.Tool {
	return llms.Tool{
		Type: "function",
		Function: &llms.FunctionDefinition{
			Name:        name,
			Description: description,
			Parameters:  params,
		},
	}
}

func resolveSafePath(absRoot, relPath string) (string, error) {
	cleaned := filepath.Clean(strings.TrimSpace(relPath))
	if cleaned == "." || cleaned == "" {
		return absRoot, nil
	}
	if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "..") {
		return "", errors.New("path escapes project root")
	}
	joined := filepath.Join(absRoot, cleaned)
	rel, err := filepath.Rel(absRoot, joined)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", errors.New("path escapes project root")
	}
	return joined, nil
}

func execListFiles(absRoot, argsJSON string) (string, error) {
	var p struct {
		Path string `json:"path"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &p)
	target, err := resolveSafePath(absRoot, p.Path)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		lines = append(lines, name)
	}
	if len(lines) == 0 {
		return "(empty directory)", nil
	}
	return strings.Join(lines, "\n"), nil
}

func execReadFile(absRoot, argsJSON string) (string, error) {
	var p struct {
		Path      string `json:"path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(absRoot, p.Path)
	if err != nil || target == absRoot {
		return "", errors.New("valid file path is required")
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		return "", err
	}
	if len(raw) > 128*1024 {
		raw = raw[:128*1024]
	}
	text := string(raw)
	if p.StartLine <= 0 && p.EndLine <= 0 {
		return text, nil
	}
	lines := strings.Split(text, "\n")
	start := max(0, p.StartLine-1)
	end := len(lines)
	if p.EndLine > 0 && p.EndLine < end {
		end = p.EndLine
	}
	if start >= end {
		return "", nil
	}
	return strings.Join(lines[start:end], "\n"), nil
}

func execWriteFile(absRoot, argsJSON string) (string, error) {
	var p struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(absRoot, p.Path)
	if err != nil || target == absRoot {
		return "", errors.New("valid file path is required")
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(target, []byte(p.Content), 0o600); err != nil {
		return "", err
	}
	return fmt.Sprintf("Wrote %d bytes to %s", len(p.Content), p.Path), nil
}

func execEditFile(absRoot, argsJSON string) (string, error) {
	var p struct {
		Path        string `json:"path"`
		Target      string `json:"target"`
		Replacement string `json:"replacement"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	targetPath, err := resolveSafePath(absRoot, p.Path)
	if err != nil || targetPath == absRoot {
		return "", errors.New("valid file path is required")
	}
	raw, err := os.ReadFile(targetPath)
	if err != nil {
		return "", err
	}
	content := string(raw)
	if !strings.Contains(content, p.Target) {
		return "", errors.New("target snippet not found in file")
	}
	updated := strings.Replace(content, p.Target, p.Replacement, 1)
	if err := os.WriteFile(targetPath, []byte(updated), 0o600); err != nil {
		return "", err
	}
	return fmt.Sprintf("Updated %s", p.Path), nil
}

func execDeletePath(absRoot, argsJSON string) (string, error) {
	var p struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(absRoot, p.Path)
	if err != nil || target == absRoot {
		return "", errors.New("cannot delete project root")
	}
	if err := os.RemoveAll(target); err != nil {
		return "", err
	}
	return fmt.Sprintf("Deleted %s", p.Path), nil
}

func execRenameOrMove(absRoot, argsJSON string) (string, error) {
	var p struct {
		Source      string `json:"source"`
		Destination string `json:"destination"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	src, err := resolveSafePath(absRoot, p.Source)
	if err != nil || src == absRoot {
		return "", errors.New("valid source path is required")
	}
	dst, err := resolveSafePath(absRoot, p.Destination)
	if err != nil || dst == absRoot {
		return "", errors.New("valid destination path is required")
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(src, dst); err != nil {
		return "", err
	}
	return fmt.Sprintf("Moved %s to %s", p.Source, p.Destination), nil
}

func execCreateFolder(absRoot, argsJSON string) (string, error) {
	var p struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(absRoot, p.Path)
	if err != nil || target == absRoot {
		return "", errors.New("valid folder path is required")
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return "", err
	}
	return fmt.Sprintf("Created folder %s", p.Path), nil
}

func execSearchFiles(absRoot, argsJSON string) (string, error) {
	var p struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	q := strings.ToLower(strings.TrimSpace(p.Query))
	if q == "" {
		return "", errors.New("query is required")
	}

	var matches []string
	_ = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "bin" || name == "dist" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(absRoot, path)
		if strings.Contains(strings.ToLower(rel), q) {
			matches = append(matches, rel)
		} else if info, err := d.Info(); err == nil && info.Size() <= 128*1024 {
			if raw, rErr := os.ReadFile(path); rErr == nil && strings.Contains(strings.ToLower(string(raw)), q) {
				matches = append(matches, rel)
			}
		}
		if len(matches) >= 30 {
			return fs.SkipAll
		}
		return nil
	})
	if len(matches) == 0 {
		return "No matches found.", nil
	}
	return strings.Join(matches, "\n"), nil
}
