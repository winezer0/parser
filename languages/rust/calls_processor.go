package rust

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessCalls Emits deferred call edges
// Implements CallProcessor interface, dispatched by Pipeline after ExtractNodes completes
func (h *RustHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustDeferredCalls(em, hc.tenv, hc.aliases, hc.calls)
}
