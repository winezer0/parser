package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls emits deferred call edges
// CallProcessor ExtractNodes Pipeline
func (h *CppHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	h.emitCppDeferredCalls(em, src, hc.calls, hc.nsMap, hc.funcRanges, hc.localTypeEnvs)
}
