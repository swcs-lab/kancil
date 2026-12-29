package diagnose

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

var pyErrLineRe = regexp.MustCompile(`line\s+(\d+)`)

func init() {
	Register([]string{".py", ".pyw"}, diagnosePython)
}

func diagnosePython(ctx context.Context, req Request) []model.CodeDiagnosticDTO {
	rawOut, err := langutil.RunStdinCheck(
		ctx,
		"python3",
		[]string{"-c", "import ast,sys\ntry:\n ast.parse(sys.stdin.read())\nexcept SyntaxError as e:\n print(f'SyntaxError:{e.lineno or 1}:{e.offset or 1}:{e.msg}', file=sys.stderr)\n sys.exit(1)\n"},
		req.Content,
	)
	if err == nil {
		return nil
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
	return nil
}
