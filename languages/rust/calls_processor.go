package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls Emits deferred call edges
// Implements CallProcessor interface, dispatched by Pipeline after ExtractNodes completes
func (h *RustHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustDeferredCalls(em, hc.tenv, hc.aliases, hc.calls, src)
}
