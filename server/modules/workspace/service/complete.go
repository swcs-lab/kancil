package service

import (
	"context"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/complete"
)

// CompleteCode returns modular language-aware autocomplete suggestions at (line, column).
func (s *Service) CompleteCode(ctx context.Context, req model.CompleteCodeRequest) []model.CompletionItemDTO {
	activePath := s.resolveActiveEditorFile(req.Root, req.FilePath)
	return complete.Complete(ctx, req.Root, activePath, req.FilePath, req.Content, req.Line, req.Column)
}
