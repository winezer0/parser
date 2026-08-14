package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessRoutes emits Python framework route edges.
// It implements the RouteProcessor interface and is scheduled after value-flow stages complete.
func (h *PyHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := langutils.GetSyntaxNodeIndex(ctx, em.Root)
	h.minePyFlaskRoutes(src, em, index)
	h.minePyFastAPIRoutes(src, em, index)
	h.minePyDjangoRoutes(src, em, index)
}
