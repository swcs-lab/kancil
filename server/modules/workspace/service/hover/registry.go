// Package hover provides modular per-language hover signature and documentation lookups.
package hover

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

// Request carries editor hover cursor context.
type Request struct {
	Root       string
	ActivePath string
	FilePath   string
	Ext        string
	Content    string
	Line       int
	Column     int
	Qualifier  string
	Symbol     string
}

// Handler resolves hover signature/docs for a language token.
type Handler func(ctx context.Context, req Request) (model.HoverInfoDTO, bool)

var registry = make(map[string]Handler)

// Register binds a hover Handler to one or more lowercase extensions or filenames.
func Register(keys []string, fn Handler) {
	for _, k := range keys {
		registry[strings.ToLower(k)] = fn
	}
}

// Hover resolves symbol hover details for the language matching filePath.
func Hover(ctx context.Context, root, activePath, filePath, content string, line, col int) (model.HoverInfoDTO, bool) {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(filePath)))
	ext := strings.ToLower(filepath.Ext(base))
	qual, sym := ExtractHoverTarget(content, line, col)
	if sym == "" {
		return model.HoverInfoDTO{}, false
	}

	req := Request{
		Root:       root,
		ActivePath: activePath,
		FilePath:   filePath,
		Ext:        ext,
		Content:    content,
		Line:       line,
		Column:     col,
		Qualifier:  qual,
		Symbol:     sym,
	}

	if fn, ok := registry[ext]; ok {
		return fn(ctx, req)
	}
	if fn, ok := registry[base]; ok {
		return fn(ctx, req)
	}
	return resolveGenericHover(ctx, req)
}

// ExtractHoverTarget finds the identifier surrounding (line, col) and any preceding '.' or '::' qualifier.
func ExtractHoverTarget(content string, line, col int) (qualifier, symbol string) {
	lines := strings.Split(content, "\n")
	if line < 1 || line > len(lines) {
		return "", ""
	}
	ln := lines[line-1]
	if ln == "" {
		return "", ""
	}
	idx := min(max(col-1, 0), len(ln)-1)
	if !langutil.IsIdentByte(ln[idx]) {
		if idx > 0 && langutil.IsIdentByte(ln[idx-1]) {
			idx--
		} else {
			return "", ""
		}
	}

	start := idx
	for start > 0 && langutil.IsIdentByte(ln[start-1]) {
		start--
	}
	end := idx + 1
	for end < len(ln) && langutil.IsIdentByte(ln[end]) {
		end++
	}
	symbol = ln[start:end]

	sepLen := 0
	if start > 0 && ln[start-1] == '.' {
		sepLen = 1
	} else if start >= 2 && ln[start-2:start] == "::" {
		sepLen = 2
	}
	if sepLen > 0 {
		qEnd := start - sepLen
		qStart := qEnd
		for qStart > 0 && langutil.IsIdentByte(ln[qStart-1]) {
			qStart--
		}
		qualifier = ln[qStart:qEnd]
	}
	return qualifier, symbol
}

// FindLocalOrSiblingDecl extracts a symbol signature line and preceding doc comments from code files.
func FindLocalOrSiblingDecl(activePath, ext, content, symbol string) (sig, docText, source string) {
	declPattern := regexp.MustCompile(`(?:^|\s)(?:export\s+(?:async\s+)?function|export\s+(?:const|let|var|class|interface|type)|public|private|protected|fn|func|function|def|class|struct|enum|interface|trait|message|service|type)\s+` + regexp.QuoteMeta(symbol) + `\b[^\n{;]*`)

	if s, d, ok := scanFileForDecl(content, declPattern); ok {
		return s, d, filepath.Base(activePath)
	}
	if ext == "" || activePath == "" {
		return "", "", ""
	}
	dir := filepath.Dir(activePath)
	activeBase := filepath.Base(activePath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", ""
	}
	scanned := 0
	for _, ent := range entries {
		if ent.IsDir() || ent.Name() == activeBase || strings.ToLower(filepath.Ext(ent.Name())) != ext {
			continue
		}
		scanned++
		if scanned > 12 {
			break
		}
		raw, readErr := os.ReadFile(filepath.Join(dir, ent.Name()))
		if readErr != nil || len(raw) > 128*1024 {
			continue
		}
		if s, d, ok := scanFileForDecl(string(raw), declPattern); ok {
			return s, d, ent.Name()
		}
	}
	return "", "", ""
}

func scanFileForDecl(src string, pattern *regexp.Regexp) (sig, docText string, found bool) {
	lines := strings.Split(src, "\n")
	for i, ln := range lines {
		loc := pattern.FindString(ln)
		if loc == "" {
			continue
		}
		sig = strings.TrimSpace(loc)
		var docs []string
		for j := i - 1; j >= 0 && j >= i-8; j-- {
			trimmed := strings.TrimSpace(lines[j])
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "*") {
				clean := strings.TrimSpace(strings.TrimLeft(trimmed, "/*# "))
				if clean != "" {
					docs = append([]string{clean}, docs...)
				}
			} else if strings.HasPrefix(trimmed, "/**") || strings.HasPrefix(trimmed, "*/") {
				continue
			} else {
				break
			}
		}
		return sig, strings.Join(docs, "\n"), true
	}
	return "", "", false
}
