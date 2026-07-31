package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls emits call edges as the CallProcessor implementation.
// It reads the deferred call list from PyHandlerContext and resolves it into EdgeCalls edges.
func (h *PyHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey)
	if !ok {
		return
	}
	h.resolveCallEdges(hc.calls, em, hc.imports, hc.tenv)
}
