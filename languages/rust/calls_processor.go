package rust

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射延迟采集的调用边和 channel 事件边
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *RustHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	emitRustDeferredCalls(em, hc.tenv, hc.aliases, hc.calls)
	emitRustChannelEvents(em, hc.calls)
}
