package rust

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessCalls 发射延迟采集的调用边
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *RustHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustDeferredCalls(em, hc.tenv, hc.aliases, hc.calls)
}
