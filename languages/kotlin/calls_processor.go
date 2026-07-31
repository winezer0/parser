package kotlin

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessCalls emits lazily collected call edges.
// Implement the CallProcessor interface, split from ValueFlowProcessor.
func (h *KtHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[ktHandlerContext](ctx, ktCtxKey)
	if !ok {
		return
	}
	h.emitDeferredCalls(em, hc.tenv, hc.aliases, hc.calls)
}
