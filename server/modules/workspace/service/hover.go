package service

import (
	"context"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/hover"
)

// HoverCode resolves signature and documentation info for the hovered symbol at (line, column).
func (s *Service) HoverCode(ctx context.Context, req model.HoverCodeRequest) model.HoverInfoDTO {
	activePath := s.resolveActiveEditorFile(req.Root, req.FilePath)
	info, ok := hover.Hover(ctx, req.Root, activePath, req.FilePath, req.Content, req.Line, req.Column)
	if !ok {
		return model.HoverInfoDTO{}
	}
	return info
}
