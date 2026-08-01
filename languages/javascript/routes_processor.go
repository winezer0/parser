package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessRoutes emits JavaScript framework routing edges
// Implement the RouteProcessor interface, which will be dispatched by Pipeline after ProcessValueFlow is completed.
func (h *JSHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineJSExpressRoutes(src, em)
	h.mineJSHonoRoutes(src, em)
	h.mineJSNextJSRoutes(src, em)
}
