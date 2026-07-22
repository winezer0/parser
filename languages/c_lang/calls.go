package c_lang

import (
	"github.com/winezer0/parser/basetypes"
)

// ProcessCalls emits call edges for delayed collection
// Implement the CallProcessor interface, which is dispatched by Pipeline after ExtractNodes is completed.
func (h *CHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cHandlerContext](ctx, cHandlerCtxKey)
	if !ok {
		return
	}
	for _, cl := range hc.calls {
		callerID := findEnclosingFunc(hc.funcRanges, cl.line)
		if callerID == "" {
			continue
		}
		toNode := basetypes.ToNode{Name: cl.name, Language: basetypes.LanguageC, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: cl.argCount}
		em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: cl.line}))
	}
}
