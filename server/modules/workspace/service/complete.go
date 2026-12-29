package service

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"kancil/server/modules/workspace/model"
)

var (
	pyImportAliasRe = regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*)(?:\s+as\s+([A-Za-z_][A-Za-z0-9_]*))?`)
	siblingDeclRe   = regexp.MustCompile(`(?:export\s+(?:async\s+)?function|export\s+(?:const|let|var|class|interface|type)|function|def|class|fn|struct|enum)\s+([A-Za-z_][A-Za-z0-9_]*)`)
)

// CompleteCode returns language-aware autocomplete suggestions at (line, column).
func (s *Service) CompleteCode(ctx context.Context, req model.CompleteCodeRequest) []model.CompletionItemDTO {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(req.FilePath)))
	activePath := s.resolveActiveEditorFile(req.Root, req.FilePath)
	qual, prefix := extractCompletionTrigger(req.Content, req.Line, req.Column)

	switch ext {
	case ".go":
		return completeGoCode(activePath, req.Content, req.Line, qual, prefix)
	case ".py":
		if qual != "" {
			if items := completePythonModule(ctx, req.Content, qual, prefix); len(items) > 0 {
				return items
			}
		}
		return completeSiblingSymbols(activePath, ext, prefix)
	default:
		return completeSiblingSymbols(activePath, ext, prefix)
	}
}

func extractCompletionTrigger(content string, line, col int) (qualifier, prefix string) {
	lines := strings.Split(content, "\n")
	if line < 1 || line > len(lines) {
		return "", ""
	}
	ln := lines[line-1]
	end := min(max(col-1, 0), len(ln))
	before := ln[:end]

	i := len(before)
	for i > 0 && isIdentByte(before[i-1]) {
		i--
	}
	prefix = before[i:]
	if i > 0 && before[i-1] == '.' {
		j := i - 1
		for j > 0 && isIdentByte(before[j-1]) {
			j--
		}
		qualifier = before[j : i-1]
	}
	return qualifier, prefix
}

func completeGoCode(activeFullPath, content string, cursorLine int, qual, prefix string) []model.CompletionItemDTO {
	fset, activeFile, files, _ := parseGoBufferAndSiblings(activeFullPath, content, parser.AllErrors)
	if activeFile == nil {
		return []model.CompletionItemDTO{}
	}

	importAliases := make(map[string]string)
	for _, imp := range activeFile.Imports {
		pkgPath := strings.Trim(imp.Path.Value, `"`)
		if pkgPath == "" {
			continue
		}
		alias := path.Base(pkgPath)
		if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
			alias = imp.Name.Name
		}
		importAliases[alias] = pkgPath
	}

	items := make([]model.CompletionItemDTO, 0, 32)
	lowerPrefix := strings.ToLower(prefix)

	if qual != "" {
		if pkgPath, ok := importAliases[qual]; ok {
			if pkg, err := stdGoImporter.Import(pkgPath); err == nil && pkg != nil {
				scope := pkg.Scope()
				for _, name := range scope.Names() {
					if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(name), lowerPrefix) {
						continue
					}
					obj := scope.Lookup(name)
					if obj == nil || !obj.Exported() {
						continue
					}
					items = append(items, objectToCompletionDTO(obj))
				}
				sortCompletions(items)
				return items
			}
		}

		// Try resolving local variable / parameter / struct expression via go/types
		if activeFile.Name != nil && len(files) > 0 {
			info := &types.Info{
				Uses: make(map[*ast.Ident]types.Object),
				Defs: make(map[*ast.Ident]types.Object),
			}
			conf := types.Config{
				Importer: stdGoImporter,
				Error:    func(error) {},
			}
			_, _ = conf.Check(activeFile.Name.Name, fset, files, info)

			var matchedType types.Type
			for id, obj := range info.Uses {
				if obj != nil && id.Name == qual {
					pos := fset.Position(id.Pos())
					if pos.Filename == activeFullPath && pos.Line <= cursorLine {
						matchedType = obj.Type()
					}
				}
			}
			if matchedType == nil {
				for id, obj := range info.Defs {
					if obj != nil && id.Name == qual {
						matchedType = obj.Type()
					}
				}
			}
			if matchedType != nil {
				seen := make(map[string]bool)
				for _, t := range []types.Type{matchedType, types.NewPointer(matchedType)} {
					ms := types.NewMethodSet(t)
					for i := 0; i < ms.Len(); i++ {
						fn := ms.At(i).Obj()
						if fn == nil || seen[fn.Name()] {
							continue
						}
						if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(fn.Name()), lowerPrefix) {
							continue
						}
						seen[fn.Name()] = true
						items = append(items, objectToCompletionDTO(fn))
					}
				}
				base := matchedType
				if ptr, ok := base.Underlying().(*types.Pointer); ok {
					base = ptr.Elem()
				}
				if st, ok := base.Underlying().(*types.Struct); ok {
					for i := 0; i < st.NumFields(); i++ {
						fld := st.Field(i)
						if fld == nil || seen[fld.Name()] {
							continue
						}
						if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(fld.Name()), lowerPrefix) {
							continue
						}
						seen[fld.Name()] = true
						items = append(items, model.CompletionItemDTO{
							Label:  fld.Name(),
							Kind:   "field",
							Detail: types.TypeString(fld.Type(), nil),
						})
					}
				}
				sortCompletions(items)
				return items
			}
		}
		return items
	}

	// Non-dot completions: imported packages + same-package symbols + Go declarations
	seen := make(map[string]bool)
	for alias, pkgPath := range importAliases {
		if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(alias), lowerPrefix) {
			continue
		}
		if seen[alias] {
			continue
		}
		seen[alias] = true
		items = append(items, model.CompletionItemDTO{
			Label:  alias,
			Kind:   "namespace",
			Detail: pkgPath,
		})
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name == nil || d.Recv != nil {
					continue
				}
				name := d.Name.Name
				if seen[name] || (lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(name), lowerPrefix)) {
					continue
				}
				seen[name] = true
				items = append(items, model.CompletionItemDTO{Label: name, Kind: "function"})
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						name := sp.Name.Name
						if !seen[name] && (lowerPrefix == "" || strings.HasPrefix(strings.ToLower(name), lowerPrefix)) {
							seen[name] = true
							items = append(items, model.CompletionItemDTO{Label: name, Kind: "type"})
						}
					case *ast.ValueSpec:
						for _, id := range sp.Names {
							name := id.Name
							if name == "_" || seen[name] {
								continue
							}
							if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(name), lowerPrefix) {
								continue
							}
							seen[name] = true
							items = append(items, model.CompletionItemDTO{Label: name, Kind: "variable"})
						}
					}
				}
			}
		}
	}
	sortCompletions(items)
	return items
}

func objectToCompletionDTO(obj types.Object) model.CompletionItemDTO {
	kind := "variable"
	switch obj.(type) {
	case *types.Func:
		kind = "function"
	case *types.TypeName:
		kind = "type"
	case *types.Const:
		kind = "constant"
	}
	detail := ""
	if obj.Type() != nil {
		detail = types.TypeString(obj.Type(), types.RelativeTo(obj.Pkg()))
	}
	return model.CompletionItemDTO{
		Label:  obj.Name(),
		Kind:   kind,
		Detail: detail,
	}
}

func sortCompletions(items []model.CompletionItemDTO) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].Label < items[j].Label
	})
	if len(items) > 100 {
		items = items[:100]
	}
}

func completePythonModule(ctx context.Context, content, qual, prefix string) []model.CompletionItemDTO {
	moduleName := qual
	for _, ln := range strings.Split(content, "\n") {
		if m := pyImportAliasRe.FindStringSubmatch(ln); len(m) >= 2 {
			mod := m[1]
			alias := m[2]
			if alias == "" {
				parts := strings.Split(mod, ".")
				alias = parts[len(parts)-1]
			}
			if alias == qual {
				moduleName = mod
				break
			}
		}
	}
	if !isSimpleModuleIdent(moduleName) {
		return nil
	}
	script := `import importlib, inspect, json, sys
mod = importlib.import_module(sys.argv[1])
out = []
for name in dir(mod):
    if name.startswith('_'):
        continue
    val = getattr(mod, name, None)
    kind = 'function' if callable(val) else 'variable'
    if inspect.isclass(val):
        kind = 'class'
    out.append({'label': name, 'kind': kind})
print(json.dumps(out[:100]))`
	rawOut, err := runStdinCheck(ctx, "python3", []string{"-c", script, moduleName}, "")
	if err != nil {
		return nil
	}
	var parsed []model.CompletionItemDTO
	if jsonErr := json.Unmarshal([]byte(strings.TrimSpace(rawOut)), &parsed); jsonErr != nil {
		return nil
	}
	lowerPrefix := strings.ToLower(prefix)
	filtered := make([]model.CompletionItemDTO, 0, len(parsed))
	for _, item := range parsed {
		if lowerPrefix == "" || strings.HasPrefix(strings.ToLower(item.Label), lowerPrefix) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func isSimpleModuleIdent(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '.' {
			return false
		}
	}
	return true
}

func completeSiblingSymbols(activeFullPath, ext, prefix string) []model.CompletionItemDTO {
	if ext == "" {
		return []model.CompletionItemDTO{}
	}
	dir := filepath.Dir(activeFullPath)
	activeBase := filepath.Base(activeFullPath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []model.CompletionItemDTO{}
	}

	lowerPrefix := strings.ToLower(prefix)
	seen := make(map[string]bool)
	items := make([]model.CompletionItemDTO, 0, 24)
	scanned := 0

	for _, ent := range entries {
		if ent.IsDir() || ent.Name() == activeBase {
			continue
		}
		if strings.ToLower(filepath.Ext(ent.Name())) != ext {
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
		matches := siblingDeclRe.FindAllStringSubmatch(string(raw), 40)
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			sym := m[1]
			if seen[sym] {
				continue
			}
			if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(sym), lowerPrefix) {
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
	sortCompletions(items)
	return items
}
