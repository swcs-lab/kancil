package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"

	"kancil/server/core/realtime"
)

// WorkspaceToolExecutor executes a workspace or system tool and returns a string output for the LLM.
type WorkspaceToolExecutor func(ctx context.Context, argsJSON string) (string, error)

type toolScope struct {
	absRoot      string
	allowOutside bool
}

// BuildWorkspaceTools creates LangChainGo tool definitions and executors strictly sandboxed to projectRoot.
func BuildWorkspaceTools(projectRoot string) ([]llms.Tool, map[string]WorkspaceToolExecutor) {
	absRoot, err := filepath.Abs(strings.TrimSpace(projectRoot))
	if err != nil || absRoot == "" {
		return nil, nil
	}
	return buildTools(toolScope{absRoot: absRoot, allowOutside: false})
}

// BuildFreeTools creates LangChainGo tool definitions and executors for no-folder chats
// with unrestricted filesystem access (defaulting relative paths and cwd to the user home directory).
func BuildFreeTools() ([]llms.Tool, map[string]WorkspaceToolExecutor) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		home, _ = filepath.Abs(".")
	}
	return buildTools(toolScope{absRoot: home, allowOutside: true})
}

func buildTools(scope toolScope) ([]llms.Tool, map[string]WorkspaceToolExecutor) {
	pathDesc := "Relative path inside the project."
	if scope.allowOutside {
		pathDesc = "File or directory path (absolute, ~/..., or relative to user home)."
	}

	defs := []llms.Tool{
		makeTool("list_files", "List files and subdirectories in a directory.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": pathDesc + " Empty for root/home."},
			},
		}),
		makeTool("read_file", "Read the text contents of a file.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":       map[string]any{"type": "string", "description": pathDesc},
				"start_line": map[string]any{"type": "integer", "description": "Optional 1-indexed start line."},
				"end_line":   map[string]any{"type": "integer", "description": "Optional 1-indexed end line."},
			},
			"required": []string{"path"},
		}),
		makeTool("write_file", "Create or overwrite a file.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":    map[string]any{"type": "string", "description": pathDesc},
				"content": map[string]any{"type": "string", "description": "Full text content to write."},
			},
			"required": []string{"path", "content"},
		}),
		makeTool("edit_file", "Replace a specific target text snippet in an existing file.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":        map[string]any{"type": "string", "description": pathDesc},
				"target":      map[string]any{"type": "string", "description": "Exact existing text to replace."},
				"replacement": map[string]any{"type": "string", "description": "Replacement text."},
			},
			"required": []string{"path", "target", "replacement"},
		}),
		makeTool("delete_path", "Delete a file or directory.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": pathDesc},
			},
			"required": []string{"path"},
		}),
		makeTool("rename_or_move", "Rename or move a file or directory.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"source":      map[string]any{"type": "string", "description": "Current path."},
				"destination": map[string]any{"type": "string", "description": "New path."},
			},
			"required": []string{"source", "destination"},
		}),
		makeTool("create_folder", "Create a directory (including nested parents).", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": pathDesc},
			},
			"required": []string{"path"},
		}),
		makeTool("search_files", "Search for text or filenames recursively.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Substring to search for in file paths or contents."},
				"root":  map[string]any{"type": "string", "description": "Optional directory to search in (defaults to project root or user home)."},
			},
			"required": []string{"query"},
		}),
		makeTool("execute_command", "Execute a shell command.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command":         map[string]any{"type": "string", "description": "Shell command to execute."},
				"cwd":             map[string]any{"type": "string", "description": "Optional working directory (free mode only; defaults to user home)."},
				"timeout_seconds": map[string]any{"type": "integer", "description": "Optional timeout in seconds (default 30, max 60)."},
			},
			"required": []string{"command"},
		}),
	}

	executors := map[string]WorkspaceToolExecutor{
		"list_files":      func(_ context.Context, args string) (string, error) { return execListFiles(scope, args) },
		"read_file":       func(_ context.Context, args string) (string, error) { return execReadFile(scope, args) },
		"write_file":      func(_ context.Context, args string) (string, error) { return notifyAfter(scope, func() (string, error) { return execWriteFile(scope, args) }) },
		"edit_file":       func(_ context.Context, args string) (string, error) { return notifyAfter(scope, func() (string, error) { return execEditFile(scope, args) }) },
		"delete_path":     func(_ context.Context, args string) (string, error) { return notifyAfter(scope, func() (string, error) { return execDeletePath(scope, args) }) },
		"rename_or_move":  func(_ context.Context, args string) (string, error) { return notifyAfter(scope, func() (string, error) { return execRenameOrMove(scope, args) }) },
		"create_folder":   func(_ context.Context, args string) (string, error) { return notifyAfter(scope, func() (string, error) { return execCreateFolder(scope, args) }) },
		"search_files":    func(_ context.Context, args string) (string, error) { return execSearchFiles(scope, args) },
		"execute_command": func(ctx context.Context, args string) (string, error) { return notifyAfter(scope, func() (string, error) { return execCommand(ctx, scope, args) }) },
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

func resolveSafePath(scope toolScope, rawPath string) (string, error) {
	trimmed := strings.TrimSpace(rawPath)
	if scope.allowOutside {
		if trimmed == "" || trimmed == "." {
			return scope.absRoot, nil
		}
		if trimmed == "~" {
			return scope.absRoot, nil
		}
		if strings.HasPrefix(trimmed, "~/") {
			return filepath.Clean(filepath.Join(scope.absRoot, trimmed[2:])), nil
		}
		if filepath.IsAbs(trimmed) {
			return filepath.Clean(trimmed), nil
		}
		return filepath.Clean(filepath.Join(scope.absRoot, trimmed)), nil
	}

	cleaned := filepath.Clean(trimmed)
	if cleaned == "." || cleaned == "" {
		return scope.absRoot, nil
	}
	if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "..") {
		return "", errors.New("path escapes project root")
	}
	joined := filepath.Join(scope.absRoot, cleaned)
	rel, err := filepath.Rel(scope.absRoot, joined)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", errors.New("path escapes project root")
	}
	return joined, nil
}

func execListFiles(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Path string `json:"path"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &p)
	target, err := resolveSafePath(scope, p.Path)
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

func execReadFile(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Path      string `json:"path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(scope, p.Path)
	if err != nil || (!scope.allowOutside && target == scope.absRoot) {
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

func execWriteFile(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(scope, p.Path)
	if err != nil || (!scope.allowOutside && target == scope.absRoot) {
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

func execEditFile(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Path        string `json:"path"`
		Target      string `json:"target"`
		Replacement string `json:"replacement"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	targetPath, err := resolveSafePath(scope, p.Path)
	if err != nil || (!scope.allowOutside && targetPath == scope.absRoot) {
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

func execDeletePath(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(scope, p.Path)
	if err != nil || target == scope.absRoot {
		return "", errors.New("cannot delete project root")
	}
	if err := os.RemoveAll(target); err != nil {
		return "", err
	}
	return fmt.Sprintf("Deleted %s", p.Path), nil
}

func execRenameOrMove(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Source      string `json:"source"`
		Destination string `json:"destination"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	src, err := resolveSafePath(scope, p.Source)
	if err != nil || (!scope.allowOutside && src == scope.absRoot) {
		return "", errors.New("valid source path is required")
	}
	dst, err := resolveSafePath(scope, p.Destination)
	if err != nil || (!scope.allowOutside && dst == scope.absRoot) {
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

func execCreateFolder(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	target, err := resolveSafePath(scope, p.Path)
	if err != nil || (!scope.allowOutside && target == scope.absRoot) {
		return "", errors.New("valid folder path is required")
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return "", err
	}
	return fmt.Sprintf("Created folder %s", p.Path), nil
}

func execSearchFiles(scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Query string `json:"query"`
		Root  string `json:"root"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	q := strings.ToLower(strings.TrimSpace(p.Query))
	if q == "" {
		return "", errors.New("query is required")
	}
	searchRoot := scope.absRoot
	if strings.TrimSpace(p.Root) != "" {
		resolved, rErr := resolveSafePath(scope, p.Root)
		if rErr != nil {
			return "", rErr
		}
		searchRoot = resolved
	}

	var matches []string
	_ = filepath.WalkDir(searchRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "bin" || name == "dist" ||
				(scope.allowOutside && (name == "Library" || name == ".Trash" || name == ".cache")) {
				return filepath.SkipDir
			}
			return nil
		}
		display := path
		if !scope.allowOutside {
			if rel, rErr := filepath.Rel(searchRoot, path); rErr == nil {
				display = rel
			}
		}
		if strings.Contains(strings.ToLower(display), q) {
			matches = append(matches, display)
		} else if info, err := d.Info(); err == nil && info.Size() <= 128*1024 {
			if raw, rErr := os.ReadFile(path); rErr == nil && strings.Contains(strings.ToLower(string(raw)), q) {
				matches = append(matches, display)
			}
		}
		if len(matches) >= 40 {
			return fs.SkipAll
		}
		return nil
	})
	if len(matches) == 0 {
		return "No matches found.", nil
	}
	return strings.Join(matches, "\n"), nil
}

func notifyAfter(scope toolScope, fn func() (string, error)) (string, error) {
	out, err := fn()
	if err == nil && !scope.allowOutside && scope.absRoot != "" {
		realtime.NotifyWorkspaceChanged(scope.absRoot)
	}
	return out, err
}

func execCommand(ctx context.Context, scope toolScope, argsJSON string) (string, error) {
	var p struct {
		Command        string `json:"command"`
		Cwd            string `json:"cwd"`
		TimeoutSeconds int    `json:"timeout_seconds"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &p); err != nil {
		return "", err
	}
	cmdStr := strings.TrimSpace(p.Command)
	if cmdStr == "" {
		return "", errors.New("command is required")
	}
	workDir := scope.absRoot
	if scope.allowOutside && strings.TrimSpace(p.Cwd) != "" {
		resolved, rErr := resolveSafePath(scope, p.Cwd)
		if rErr != nil {
			return "", rErr
		}
		workDir = resolved
	}
	timeout := 30 * time.Second
	if p.TimeoutSeconds > 0 {
		if p.TimeoutSeconds > 60 {
			p.TimeoutSeconds = 60
		}
		timeout = time.Duration(p.TimeoutSeconds) * time.Second
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "sh", "-c", cmdStr)
	cmd.Dir = workDir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	output := buf.String()
	const maxOut = 16 * 1024
	if len(output) > maxOut {
		output = output[:maxOut] + "\n...[truncated]"
	}
	if err != nil {
		return fmt.Sprintf("Exit error: %v\n%s", err, output), nil
	}
	if strings.TrimSpace(output) == "" {
		return "Command completed with exit code 0 (no output).", nil
	}
	return output, nil
}

// RequiresApproval evaluates whether a workspace tool call needs explicit user approval
// under the active execution mode: "review", "auto" (default), or "turbo".
func RequiresApproval(executionMode, toolName, argsJSON string) (bool, string) {
	mode := strings.ToLower(strings.TrimSpace(executionMode))
	if mode == "" {
		mode = "auto"
	}
	if mode == "turbo" {
		return false, ""
	}

	isMutating := toolName == "write_file" ||
		toolName == "edit_file" ||
		toolName == "delete_path" ||
		toolName == "rename_or_move" ||
		toolName == "create_folder" ||
		toolName == "execute_command"

	if !isMutating {
		return false, ""
	}

	if mode == "review" {
		return true, fmt.Sprintf("Review mode requires approval for %s", toolName)
	}

	// Auto mode: allow non-destructive actions, require approval for deletions/destructive commands.
	if toolName == "delete_path" {
		return true, "Deleting files or directories requires approval in Auto mode"
	}
	if toolName == "execute_command" {
		var p struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal([]byte(argsJSON), &p)
		if isDestructiveCommand(p.Command) {
			return true, "Destructive or deletion command requires approval in Auto mode"
		}
	}
	return false, ""
}

func isDestructiveCommand(cmd string) bool {
	lower := " " + strings.ToLower(strings.TrimSpace(cmd)) + " "
	patterns := []string{
		" rm ",
		"\trm ",
		";rm ",
		"&&rm ",
		"|rm ",
		" rmdir ",
		" unlink ",
		" shred ",
		" srm ",
		"drop table",
		"drop database",
		"drop index",
		"drop schema",
		"delete from",
		"truncate ",
		"mkfs",
		" dd ",
		"> /dev/",
	}
	for _, pat := range patterns {
		if strings.Contains(lower, pat) {
			return true
		}
	}
	return false
}
