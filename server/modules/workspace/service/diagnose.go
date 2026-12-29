package service

import (
	"bytes"
	"context"
	"go/parser"
	"go/scanner"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kancil/server/modules/workspace/model"
)

var (
	pyErrLineRe   = regexp.MustCompile(`line\s+(\d+)`)
	bashErrLineRe = regexp.MustCompile(`line\s+(\d+):\s*(.+)`)
	phpErrLineRe  = regexp.MustCompile(`Parse error:\s*(.+?)\s+in\s+.*?\s+on line\s+(\d+)`)
)

// DiagnoseCode inspects unsaved editor buffer content for syntax errors across supported languages.
func (s *Service) DiagnoseCode(ctx context.Context, filePath, content string) []model.CodeDiagnosticDTO {
	if strings.TrimSpace(content) == "" {
		return []model.CodeDiagnosticDTO{}
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filePath)))
	switch ext {
	case ".go":
		return diagnoseGoCode(filePath, content)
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

func diagnoseGoCode(filePath, content string) []model.CodeDiagnosticDTO {
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, filePath, content, parser.AllErrors)
	if err == nil {
		return []model.CodeDiagnosticDTO{}
	}

	var out []model.CodeDiagnosticDTO
	if list, ok := err.(scanner.ErrorList); ok {
		for _, item := range list {
			if len(out) >= 25 {
				break
			}
			line := item.Pos.Line
			if line < 1 {
				line = 1
			}
			col := item.Pos.Column
			if col < 1 {
				col = 1
			}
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
		[]string{"-c", "import ast,sys,traceback\ntry:\n ast.parse(sys.stdin.read())\nexcept SyntaxError as e:\n print(f'SyntaxError:{e.lineno or 1}:{e.offset or 1}:{e.msg}', file=sys.stderr)\n sys.exit(1)\n"},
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
				if line < 1 {
					line = 1
				}
				if col < 1 {
					col = 1
				}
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
