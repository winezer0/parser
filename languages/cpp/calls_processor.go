package cpp

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessCalls emits deferred call edges
// CallProcessor ExtractNodes Pipeline
func (h *CppHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	h.emitCppDeferredCalls(em, src, hc.calls, hc.nsMap)
}
