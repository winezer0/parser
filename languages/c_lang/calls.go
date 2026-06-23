package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射延迟采集的调用边
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *CHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cHandlerContext](ctx, cHandlerCtxKey)
	if !ok {
		return
	}
	for _, cl := range hc.calls {
		callerID := findEnclosingFunc(hc.funcRanges, cl.line)
		if callerID == "" {
			continue
		}
		toNode := langutils.BuildSymbolToNode(cl.name, "c", basetypes.KindFunction)
		toNode.ArgCount = cl.argCount
		em.AddEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, cl.line)
	}
}
