// Package complete provides modular per-language autocomplete engines for CodeMirror.
package complete

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

// Request carries editor cursor context for computing autocomplete items.
type Request struct {
	Root       string
	ActivePath string
	FilePath   string
	Ext        string
	Content    string
	Line       int
	Column     int
	Qualifier  string
	Prefix     string
}

// Handler resolves completion items for a language context.
type Handler func(ctx context.Context, req Request) []model.CompletionItemDTO

// Catalog configures data-driven member/keyword completion for a language.
type Catalog struct {
	Members  map[string][]model.CompletionItemDTO
	Keywords []model.CompletionItemDTO
}

var (
	registry      = make(map[string]Handler)
	siblingDeclRe = regexp.MustCompile(`(?:export\s+(?:async\s+)?function|export\s+(?:const|let|var|class|interface|type)|public|private|protected|fn|func|function|def|class|struct|enum|interface|trait|message|service|type)\s+([A-Za-z_][A-Za-z0-9_]*)`)
)

// Register binds a completion Handler to one or more lowercase extensions (or exact lowercase filenames like "dockerfile").
func Register(keys []string, fn Handler) {
	for _, k := range keys {
		registry[strings.ToLower(k)] = fn
	}
}

// Complete dispatches autocomplete to the registered language handler or falls back to sibling symbols.
func Complete(ctx context.Context, root, activePath, filePath, content string, line, col int) []model.CompletionItemDTO {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(filePath)))
	ext := strings.ToLower(filepath.Ext(base))
	qual, prefix := ExtractTrigger(content, line, col)

	req := Request{
		Root:       root,
		ActivePath: activePath,
		FilePath:   filePath,
		Ext:        ext,
		Content:    content,
		Line:       line,
		Column:     col,
		Qualifier:  qual,
		Prefix:     prefix,
	}

	if fn, ok := registry[ext]; ok {
		return FilterSort(fn(ctx, req), prefix)
	}
	if fn, ok := registry[base]; ok {
		return FilterSort(fn(ctx, req), prefix)
	}
	return FilterSort(ScanSiblingSymbols(activePath, ext, prefix), prefix)
}

// ExtractTrigger inspects text immediately before (line, col) for dot/colon qualifiers and identifier prefixes.
func ExtractTrigger(content string, line, col int) (qualifier, prefix string) {
	lines := strings.Split(content, "\n")
	if line < 1 || line > len(lines) {
		return "", ""
	}
	ln := lines[line-1]
	end := min(max(col-1, 0), len(ln))
	before := ln[:end]

	i := len(before)
	for i > 0 && langutil.IsIdentByte(before[i-1]) {
		i--
	}
	prefix = before[i:]
	sepLen := 0
	if i > 0 && before[i-1] == '.' {
		sepLen = 1
	} else if i >= 2 && before[i-2:i] == "::" {
		sepLen = 2
	}
	if sepLen > 0 {
		j := i - sepLen
		for j > 0 && langutil.IsIdentByte(before[j-1]) {
			j--
		}
		qualifier = before[j : i-sepLen]
	}
	return qualifier, prefix
}

// StaticCatalogCompleter returns a Handler backed by a static Catalog plus sibling workspace declarations.
func StaticCatalogCompleter(cat Catalog, includeSiblings bool) Handler {
	return func(_ context.Context, req Request) []model.CompletionItemDTO {
		if req.Qualifier != "" {
			if members, ok := cat.Members[req.Qualifier]; ok {
				return append([]model.CompletionItemDTO(nil), members...)
			}
			// Also match case-insensitively for namespaces like std/Console/Math
			for k, members := range cat.Members {
				if strings.EqualFold(k, req.Qualifier) {
					return append([]model.CompletionItemDTO(nil), members...)
				}
			}
			return nil
		}

		items := make([]model.CompletionItemDTO, 0, len(cat.Members)+len(cat.Keywords)+12)
		for ns := range cat.Members {
			items = append(items, model.CompletionItemDTO{Label: ns, Kind: "namespace"})
		}
		items = append(items, cat.Keywords...)
		if includeSiblings {
			items = append(items, ScanSiblingSymbols(req.ActivePath, req.Ext, req.Prefix)...)
		}
		return items
	}
}

// ScanSiblingSymbols collects exported or top-level symbol declarations from same-extension sibling files.
func ScanSiblingSymbols(activeFullPath, ext, prefix string) []model.CompletionItemDTO {
	if ext == "" {
		return nil
	}
	dir := filepath.Dir(activeFullPath)
	activeBase := filepath.Base(activeFullPath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	lowerPrefix := strings.ToLower(prefix)
	seen := make(map[string]bool)
	var items []model.CompletionItemDTO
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
		for _, m := range siblingDeclRe.FindAllStringSubmatch(string(raw), 40) {
			if len(m) < 2 {
				continue
			}
			sym := m[1]
			if seen[sym] || (lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(sym), lowerPrefix)) {
				continue
			}
			seen[sym] = true
			items = append(items, model.CompletionItemDTO{
				Label:  sym,
				Kind:   "function",
				Detail: ent.Name(),
			})
		}
	}
	return items
}

// FilterSort deduplicates, case-insensitively filters by prefix, sorts alphabetically, and caps results.
func FilterSort(items []model.CompletionItemDTO, prefix string) []model.CompletionItemDTO {
	if len(items) == 0 {
		return []model.CompletionItemDTO{}
	}
	lowerPrefix := strings.ToLower(prefix)
	seen := make(map[string]bool, len(items))
	out := make([]model.CompletionItemDTO, 0, min(len(items), 100))
	for _, it := range items {
		if seen[it.Label] {
			continue
		}
		if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(it.Label), lowerPrefix) {
			continue
		}
		seen[it.Label] = true
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Label < out[j].Label
	})
	if len(out) > 100 {
		return out[:100]
	}
	return out
}

func kwList(labels ...string) []model.CompletionItemDTO {
	out := make([]model.CompletionItemDTO, 0, len(labels))
	for _, l := range labels {
		out = append(out, model.CompletionItemDTO{Label: l, Kind: "keyword"})
	}
	return out
}
