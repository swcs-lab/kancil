package service

import (
	"context"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/diagnose"
)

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

// DiagnoseCode inspects unsaved editor buffer content across supported programming languages.
func (s *Service) DiagnoseCode(ctx context.Context, root, filePath, content string) []model.CodeDiagnosticDTO {
	activePath := s.resolveActiveEditorFile(root, filePath)
	return diagnose.Diagnose(ctx, root, activePath, filePath, content)
}
