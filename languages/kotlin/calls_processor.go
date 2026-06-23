package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射延迟收集的调用边。
// 实现 CallProcessor 接口，从 DataflowProcessor 拆分而来。
func (h *KtHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[ktHandlerContext](ctx, ktCtxKey)
	if !ok {
		return
	}
	h.emitDeferredCalls(em, hc.tenv, hc.aliases, hc.calls)
}
