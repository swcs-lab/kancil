// Package langutil shares Go AST/type-checking and bounded stdin runner helpers
// between workspace completion and diagnostics subpackages.
package langutil

import (
	"bytes"
	"context"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type cachedGoImporter struct {
	mu    sync.Mutex
	fset  *token.FileSet
	base  types.Importer
	cache map[string]*types.Package
}

// StdGoImporter caches in-memory Go standard library packages parsed from source.
var StdGoImporter = &cachedGoImporter{
	fset:  token.NewFileSet(),
	cache: make(map[string]*types.Package),
}

// Import returns a completed types.Package from cache or source importer.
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

// IsIdentByte reports whether b can belong to a programming language identifier.
func IsIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// ParseGoBufferAndSiblings parses an unsaved Go buffer together with sibling same-package Go files.
func ParseGoBufferAndSiblings(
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
				if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || ent.Name() == activeBase {
					continue
				}
				if !isTestActive && strings.HasSuffix(ent.Name(), "_test.go") {
					continue
				}
				sibPath := filepath.Join(dir, ent.Name())
				sibFile, sibErr := parser.ParseFile(fset, sibPath, nil, mode&parser.ParseComments)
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

// RunStdinCheck executes a local toolchain binary against stdin content within a short timeout.
func RunStdinCheck(ctx context.Context, bin string, args []string, content string) (string, error) {
	if _, err := exec.LookPath(bin); err != nil {
		return "", err
	}
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(checkCtx, bin, args...)
	if content != "" {
		cmd.Stdin = strings.NewReader(content)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}
