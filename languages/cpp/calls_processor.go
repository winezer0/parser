package cpp

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessCalls 发射延迟采集的调用边
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *CppHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	h.emitCppDeferredCalls(em, src, hc.calls, hc.nsMap)
}
