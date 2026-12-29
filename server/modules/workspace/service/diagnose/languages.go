package diagnose

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

var (
	shellErrLineRe = regexp.MustCompile(`line\s+(\d+):\s*(.+)`)
	phpErrLineRe   = regexp.MustCompile(`Parse error:\s*(.+?)\s+in\s+.*?\s+on line\s+(\d+)`)
	rubyErrLineRe  = regexp.MustCompile(`-:(\d+):\s*(.+)`)
	perlErrLineRe  = regexp.MustCompile(`at\s+-\s+line\s+(\d+)`)
)

func init() {
	Register([]string{".sh", ".bash", ".zsh"}, diagnoseShell)
	Register([]string{".php"}, diagnosePHP)
	Register([]string{".rb", ".rake"}, diagnoseRuby)
	Register([]string{".pl", ".pm"}, diagnosePerl)
	Register([]string{".lua"}, diagnoseLua)
	Register([]string{
		".c", ".h", ".cpp", ".cc", ".cxx", ".hpp",
		".rs", ".java", ".kt", ".kts", ".cs", ".swift", ".dart", ".scala",
		".ts", ".tsx", ".jsx", ".css", ".scss", ".less", ".proto", ".zig",
	}, diagnoseBalanced)
}

func diagnoseShell(ctx context.Context, req Request) []model.CodeDiagnosticDTO {
	bin := "sh"
	switch req.Ext {
	case ".bash":
		bin = "bash"
	case ".zsh":
		bin = "zsh"
	}
	rawOut, err := langutil.RunStdinCheck(ctx, bin, []string{"-n"}, req.Content)
	if err == nil {
		return nil
	}
	if m := shellErrLineRe.FindStringSubmatch(rawOut); len(m) == 3 {
		line, _ := strconv.Atoi(m[1])
		return []model.CodeDiagnosticDTO{
			{Line: max(line, 1), Column: 1, EndColumn: 2, Severity: "error", Message: strings.TrimSpace(m[2]), Source: bin},
		}
	}
	return nil
}

func diagnosePHP(ctx context.Context, req Request) []model.CodeDiagnosticDTO {
	rawOut, err := langutil.RunStdinCheck(ctx, "php", []string{"-l"}, req.Content)
	if err == nil {
		return nil
	}
	if m := phpErrLineRe.FindStringSubmatch(rawOut); len(m) == 3 {
		line, _ := strconv.Atoi(m[2])
		return []model.CodeDiagnosticDTO{
			{Line: max(line, 1), Column: 1, EndColumn: 2, Severity: "error", Message: strings.TrimSpace(m[1]), Source: "php"},
		}
	}
	return nil
}

func diagnoseRuby(ctx context.Context, req Request) []model.CodeDiagnosticDTO {
	rawOut, err := langutil.RunStdinCheck(ctx, "ruby", []string{"-c", "-"}, req.Content)
	if err != nil {
		if m := rubyErrLineRe.FindStringSubmatch(rawOut); len(m) == 3 {
			line, _ := strconv.Atoi(m[1])
			return []model.CodeDiagnosticDTO{
				{Line: max(line, 1), Column: 1, EndColumn: 2, Severity: "error", Message: strings.TrimSpace(m[2]), Source: "ruby"},
			}
		}
		return CheckBalancedDelimiters(req.Content, "ruby")
	}
	return nil
}

func diagnosePerl(ctx context.Context, req Request) []model.CodeDiagnosticDTO {
	rawOut, err := langutil.RunStdinCheck(ctx, "perl", []string{"-c", "-"}, req.Content)
	if err != nil {
		if m := perlErrLineRe.FindStringSubmatch(rawOut); len(m) == 2 {
			line, _ := strconv.Atoi(m[1])
			return []model.CodeDiagnosticDTO{
				{Line: max(line, 1), Column: 1, EndColumn: 2, Severity: "error", Message: strings.TrimSpace(rawOut), Source: "perl"},
			}
		}
		return CheckBalancedDelimiters(req.Content, "perl")
	}
	return nil
}

func diagnoseLua(ctx context.Context, req Request) []model.CodeDiagnosticDTO {
	rawOut, err := langutil.RunStdinCheck(ctx, "luac", []string{"-p", "-"}, req.Content)
	if err != nil {
		if m := rubyErrLineRe.FindStringSubmatch(rawOut); len(m) == 3 {
			line, _ := strconv.Atoi(m[1])
			return []model.CodeDiagnosticDTO{
				{Line: max(line, 1), Column: 1, EndColumn: 2, Severity: "error", Message: strings.TrimSpace(m[2]), Source: "luac"},
			}
		}
		return nil
	}
	return nil
}

func diagnoseBalanced(_ context.Context, req Request) []model.CodeDiagnosticDTO {
	src := strings.TrimPrefix(req.Ext, ".")
	if src == "" {
		src = "syntax"
	}
	return CheckBalancedDelimiters(req.Content, src)
}
