package diagnose

import (
	"context"
	"encoding/json"
	"strings"

	"kancil/server/modules/workspace/model"
)

func init() {
	Register([]string{".json"}, diagnoseJSON)
}

func diagnoseJSON(_ context.Context, req Request) []model.CodeDiagnosticDTO {
	var v any
	err := json.Unmarshal([]byte(req.Content), &v)
	if err == nil {
		return nil
	}
	line, col := 1, 1
	if se, ok := err.(*json.SyntaxError); ok && se.Offset > 0 {
		prefix := req.Content[:min(int(se.Offset), len(req.Content))]
		line = strings.Count(prefix, "\n") + 1
		lastNL := strings.LastIndexByte(prefix, '\n')
		if lastNL >= 0 {
			col = len(prefix) - lastNL
		} else {
			col = len(prefix) + 1
		}
	}
	return []model.CodeDiagnosticDTO{
		{
			Line:      max(line, 1),
			Column:    max(col, 1),
			EndColumn: max(col, 1) + 1,
			Severity:  "error",
			Message:   err.Error(),
			Source:    "json",
		},
	}
}
