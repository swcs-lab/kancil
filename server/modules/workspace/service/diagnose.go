package service

import (
	"bytes"
	"context"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"kancil/server/modules/workspace/model"
)

var (
	pyErrLineRe   = regexp.MustCompile(`line\s+(\d+)`)
	bashErrLineRe = regexp.MustCompile(`line\s+(\d+):\s*(.+)`)
	phpErrLineRe  = regexp.MustCompile(`Parse error:\s*(.+?)\s+in\s+.*?\s+on line\s+(\d+)`)
)

type cachedGoImporter struct {
	mu    sync.Mutex
	fset  *token.FileSet
	base  types.Importer
	cache map[string]*types.Package
}

var stdGoImporter = &cachedGoImporter{
	fset:  token.NewFileSet(),
	cache: make(map[string]*types.Package),
}

func (c *cachedGoImporter) Import(pkgPath string) (*types.Package, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if pkg, ok := c.cache[pkgPath]; ok && pkg.Complete() {
		return pkg, nil
	}
	if c.base == nil {
		c.base = importer.ForCompiler(c.fset, "source", nil)
	}
	pkg, err := c.base.Import(pkgPath)
	if err == nil && pkg != nil && pkg.Complete() {
		c.cache[pkgPath] = pkg
	}
	return pkg, err
}

func (s *Service) resolveActiveEditorFile(root, filePath string) string {
	cleaned := strings.TrimSpace(filePath)
	if strings.TrimSpace(root) != "" {
		if rootDir, err := s.resolveRoot(root); err == nil {
			if abs, _, pathErr := resolveSafePath(rootDir, cleaned); pathErr == nil {
				return abs
			}
		}
	}
	if rootDir, err := s.resolveRoot(""); err == nil {
		if abs, _, pathErr := resolveSafePath(rootDir, cleaned); pathErr == nil {
			return abs
		}
	}
	return cleaned
}

func parseGoBufferAndSiblings(
	activeFullPath, content string,
	mode parser.Mode,
) (*token.FileSet, *ast.File, []*ast.File, error) {
	fset := token.NewFileSet()
	activeFile, parseErr := parser.ParseFile(fset, activeFullPath, content, mode)
	files := []*ast.File{}
	if activeFile != nil {
		files = append(files, activeFile)
	}

	if activeFile != nil && activeFile.Name != nil {
		dir := filepath.Dir(activeFullPath)
		activeBase := filepath.Base(activeFullPath)
		isTestActive := strings.HasSuffix(activeBase, "_test.go")
		if entries, err := os.ReadDir(dir); err == nil {
			for _, ent := range entries {
				if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") {
					continue
				}
				if ent.Name() == activeBase {
					continue
				}
				if !isTestActive && strings.HasSuffix(ent.Name(), "_test.go") {
					continue
				}
				sibPath := filepath.Join(dir, ent.Name())
				sibFile, sibErr := parser.ParseFile(fset, sibPath, nil, 0)
				if sibErr != nil || sibFile == nil || sibFile.Name == nil {
					continue
				}
				if sibFile.Name.Name != activeFile.Name.Name {
					continue
				}
				files = append(files, sibFile)
			}
		}
	}

	return fset, activeFile, files, parseErr
}

// DiagnoseCode inspects unsaved editor buffer content for syntax and semantic errors across supported languages.
func (s *Service) DiagnoseCode(ctx context.Context, root, filePath, content string) []model.CodeDiagnosticDTO {
	if strings.TrimSpace(content) == "" {
		return []model.CodeDiagnosticDTO{}
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filePath)))
	switch ext {
	case ".go":
		activePath := s.resolveActiveEditorFile(root, filePath)
		return diagnoseGoCode(activePath, content)
	case ".py":
		return diagnosePythonCode(ctx, content)
	case ".sh", ".bash":
		return diagnoseShellCode(ctx, ext, content)
	case ".php":
		return diagnosePHPCode(ctx, content)
	default:
		return []model.CodeDiagnosticDTO{}
	}
}

func diagnoseGoCode(activeFullPath, content string) []model.CodeDiagnosticDTO {
	fset, activeFile, files, err := parseGoBufferAndSiblings(activeFullPath, content, parser.AllErrors)
	if err != nil {
		var out []model.CodeDiagnosticDTO
		if list, ok := err.(scanner.ErrorList); ok {
			for _, item := range list {
				if len(out) >= 25 {
					break
				}
				line := max(item.Pos.Line, 1)
				col := max(item.Pos.Column, 1)
				out = append(out, model.CodeDiagnosticDTO{
					Line:      line,
					Column:    col,
					EndColumn: col + 1,
					Severity:  "error",
					Message:   item.Msg,
					Source:    "go/parser",
				})
			}
			return out
		}
		return []model.CodeDiagnosticDTO{
			{
				Line:      1,
				Column:    1,
				EndColumn: 2,
				Severity:  "error",
				Message:   err.Error(),
				Source:    "go/parser",
			},
		}
	}

	if activeFile == nil || activeFile.Name == nil || len(files) == 0 {
		return []model.CodeDiagnosticDTO{}
	}

	lines := strings.Split(content, "\n")
	var typeErrors []model.CodeDiagnosticDTO
	conf := types.Config{
		Importer: stdGoImporter,
		Error: func(e error) {
			if len(typeErrors) >= 25 {
				return
			}
			te, ok := e.(types.Error)
			if !ok {
				return
			}
			// Skip third-party module import failures when no compiled module cache is available in-memory
			if strings.Contains(te.Msg, "could not import ") {
				return
			}
			pos := fset.Position(te.Pos)
			if pos.Filename != activeFullPath || pos.Line < 1 {
				return
			}
			col := max(pos.Column, 1)
			endCol := col + 1
			if pos.Line <= len(lines) {
				ln := lines[pos.Line-1]
				idx := col - 1
				for idx < len(ln) && (isIdentByte(ln[idx])) {
					idx++
				}
				if idx+1 > endCol {
					endCol = idx + 1
				}
			}
			typeErrors = append(typeErrors, model.CodeDiagnosticDTO{
				Line:      pos.Line,
				Column:    col,
				EndColumn: endCol,
				Severity:  "error",
				Message:   te.Msg,
				Source:    "go/types",
			})
		},
	}

	_, _ = conf.Check(activeFile.Name.Name, fset, files, nil)
	if typeErrors == nil {
		return []model.CodeDiagnosticDTO{}
	}
	return typeErrors
}

func isIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func runStdinCheck(ctx context.Context, bin string, args []string, content string) (string, error) {
	if _, err := exec.LookPath(bin); err != nil {
		return "", err
	}
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(checkCtx, bin, args...)
	cmd.Stdin = strings.NewReader(content)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func diagnosePythonCode(ctx context.Context, content string) []model.CodeDiagnosticDTO {
	rawOut, err := runStdinCheck(
		ctx,
		"python3",
		[]string{"-c", "import ast,sys\ntry:\n ast.parse(sys.stdin.read())\nexcept SyntaxError as e:\n print(f'SyntaxError:{e.lineno or 1}:{e.offset or 1}:{e.msg}', file=sys.stderr)\n sys.exit(1)\n"},
		content,
	)
	if err == nil {
		return []model.CodeDiagnosticDTO{}
	}
	for _, ln := range strings.Split(rawOut, "\n") {
		if strings.HasPrefix(ln, "SyntaxError:") {
			parts := strings.SplitN(ln, ":", 4)
			if len(parts) == 4 {
				line, _ := strconv.Atoi(parts[1])
				col, _ := strconv.Atoi(parts[2])
				line = max(line, 1)
				col = max(col, 1)
				return []model.CodeDiagnosticDTO{
					{
						Line:      line,
						Column:    col,
						EndColumn: col + 1,
						Severity:  "error",
						Message:   strings.TrimSpace(parts[3]),
						Source:    "python3",
					},
				}
			}
		}
	}
	if m := pyErrLineRe.FindStringSubmatch(rawOut); len(m) == 2 {
		line, _ := strconv.Atoi(m[1])
		return []model.CodeDiagnosticDTO{
			{Line: max(line, 1), Column: 1, EndColumn: 2, Severity: "error", Message: "Python syntax error", Source: "python3"},
		}
	}
	return []model.CodeDiagnosticDTO{}
}

func diagnoseShellCode(ctx context.Context, ext, content string) []model.CodeDiagnosticDTO {
	bin := "sh"
	if ext == ".bash" {
		bin = "bash"
	}
	rawOut, err := runStdinCheck(ctx, bin, []string{"-n"}, content)
	if err == nil {
		return []model.CodeDiagnosticDTO{}
	}
	if m := bashErrLineRe.FindStringSubmatch(rawOut); len(m) == 3 {
		line, _ := strconv.Atoi(m[1])
		return []model.CodeDiagnosticDTO{
			{
				Line:      max(line, 1),
				Column:    1,
				EndColumn: 2,
				Severity:  "error",
				Message:   strings.TrimSpace(m[2]),
				Source:    bin,
			},
		}
	}
	return []model.CodeDiagnosticDTO{}
}

func diagnosePHPCode(ctx context.Context, content string) []model.CodeDiagnosticDTO {
	rawOut, err := runStdinCheck(ctx, "php", []string{"-l"}, content)
	if err == nil {
		return []model.CodeDiagnosticDTO{}
	}
	if m := phpErrLineRe.FindStringSubmatch(rawOut); len(m) == 3 {
		line, _ := strconv.Atoi(m[2])
		return []model.CodeDiagnosticDTO{
			{
				Line:      max(line, 1),
				Column:    1,
				EndColumn: 2,
				Severity:  "error",
				Message:   strings.TrimSpace(m[1]),
				Source:    "php",
			},
		}
	}
	return []model.CodeDiagnosticDTO{}
}
