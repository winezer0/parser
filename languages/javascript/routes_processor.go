package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessRoutes emits JavaScript framework routing edges
// Implement the RouteProcessor interface, dispatched after value-flow stages complete.
func (h *JSHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := langutils.GetSyntaxNodeIndex(ctx, em.Root)
	h.mineJSExpressRoutes(src, em, index)
	h.emitJSFastifyRoutes(index, src, em)
	h.mineJSHonoRoutes(src, em, index)
	h.mineJSNextJSRoutes(src, em, index)
}
