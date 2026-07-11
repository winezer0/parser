package python

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射调用边（CallProcessor 接口实现）
// 从 PyHandlerContext 读取延迟调用列表并解析为 EdgeCalls 边
func (h *PyHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey)
	if !ok {
		return
	}
	h.resolveCallEdges(hc.calls, em, hc.imports, hc.tenv)
}
