package diagnose

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kancil/server/modules/workspace/model"
)

var nodeLineRe = regexp.MustCompile(`:(\d+)\n`)

func init() {
	Register([]string{".js", ".mjs", ".cjs"}, diagnoseJS)
}

func diagnoseJS(ctx context.Context, req Request) []model.CodeDiagnosticDTO {
	if _, err := exec.LookPath("node"); err != nil {
		return CheckBalancedDelimiters(req.Content, "javascript")
	}

	tmp, err := os.CreateTemp("", "kancil-js-*"+req.Ext)
	if err != nil {
		return CheckBalancedDelimiters(req.Content, "javascript")
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if _, wErr := tmp.WriteString(req.Content); wErr != nil {
		_ = tmp.Close()
		return nil
	}
	_ = tmp.Close()

	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, cmdErr := exec.CommandContext(checkCtx, "node", "--check", tmpPath).CombinedOutput()
	if cmdErr == nil {
		return nil
	}

	raw := string(out)
	line := 1
	if m := nodeLineRe.FindStringSubmatch(raw); len(m) == 2 {
		if n, pErr := strconv.Atoi(m[1]); pErr == nil && n > 0 {
			line = n
		}
	}
	msg := "JavaScript syntax error"
	for _, ln := range strings.Split(raw, "\n") {
		if strings.Contains(ln, "SyntaxError:") {
			msg = strings.TrimSpace(ln)
			break
		}
	}
	return []model.CodeDiagnosticDTO{
		{
			Line:      line,
			Column:    1,
			EndColumn: 2,
			Severity:  "error",
			Message:   msg,
			Source:    "node",
		},
	}
}
