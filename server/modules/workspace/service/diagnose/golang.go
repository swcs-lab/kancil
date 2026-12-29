package diagnose

import (
	"context"
	"go/parser"
	"go/scanner"
	"go/types"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

func init() {
	Register([]string{".go"}, diagnoseGo)
}

func diagnoseGo(_ context.Context, req Request) []model.CodeDiagnosticDTO {
	fset, activeFile, files, err := langutil.ParseGoBufferAndSiblings(req.ActivePath, req.Content, parser.AllErrors)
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
		return nil
	}

	lines := strings.Split(req.Content, "\n")
	var typeErrors []model.CodeDiagnosticDTO
	conf := types.Config{
		Importer: langutil.StdGoImporter,
		Error: func(e error) {
			if len(typeErrors) >= 25 {
				return
			}
			te, ok := e.(types.Error)
			if !ok || strings.Contains(te.Msg, "could not import ") {
				return
			}
			pos := fset.Position(te.Pos)
			if pos.Filename != req.ActivePath || pos.Line < 1 {
				return
			}
			col := max(pos.Column, 1)
			endCol := col + 1
			if pos.Line <= len(lines) {
				ln := lines[pos.Line-1]
				idx := col - 1
				for idx < len(ln) && langutil.IsIdentByte(ln[idx]) {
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
	return typeErrors
}
