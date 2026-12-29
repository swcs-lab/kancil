package diagnose

import (
	"context"
	"encoding/xml"
	"io"
	"strings"

	"kancil/server/modules/workspace/model"
)

func init() {
	Register([]string{".xml", ".svg"}, diagnoseXML)
}

func diagnoseXML(_ context.Context, req Request) []model.CodeDiagnosticDTO {
	dec := xml.NewDecoder(strings.NewReader(req.Content))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			line := 1
			if se, ok := err.(*xml.SyntaxError); ok && se.Line > 0 {
				line = se.Line
			}
			return []model.CodeDiagnosticDTO{
				{
					Line:      line,
					Column:    1,
					EndColumn: 2,
					Severity:  "error",
					Message:   err.Error(),
					Source:    "xml",
				},
			}
		}
	}
}
