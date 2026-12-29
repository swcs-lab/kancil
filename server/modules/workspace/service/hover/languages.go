package hover

import (
	"context"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/complete"
)

func resolveGenericHover(ctx context.Context, req Request) (model.HoverInfoDTO, bool) {
	// 1. Check local/sibling declaration + attached doc comments
	if sig, docText, src := FindLocalOrSiblingDecl(req.ActivePath, req.Ext, req.Content, req.Symbol); sig != "" {
		return model.HoverInfoDTO{
			Symbol:        req.Symbol,
			Signature:     sig,
			Documentation: docText,
			Kind:          "function",
			Source:        src,
		}, true
	}

	// 2. Reuse complete catalogs across all registered languages cleanly without duplication
	synthLine := req.Symbol
	col := len(synthLine) + 1
	if req.Qualifier != "" {
		synthLine = req.Qualifier + "." + req.Symbol
		col = len(synthLine) + 1
	}
	items := complete.Complete(ctx, req.Root, req.ActivePath, req.FilePath, synthLine, 1, col)
	for _, item := range items {
		if strings.EqualFold(item.Label, req.Symbol) {
			sig := item.Label
			if item.Detail != "" {
				sig = item.Label + " " + item.Detail
			}
			src := strings.TrimPrefix(req.Ext, ".")
			if req.Qualifier != "" {
				src = req.Qualifier
			}
			return model.HoverInfoDTO{
				Symbol:    item.Label,
				Signature: sig,
				Kind:      item.Kind,
				Source:    src,
			}, true
		}
	}
	return model.HoverInfoDTO{}, false
}
