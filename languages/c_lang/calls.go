package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls emits call edges for delayed collection
// Implement the CallProcessor interface, which is dispatched by Pipeline after ExtractNodes is completed.
func (h *CHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cHandlerContext](ctx, cHandlerCtxKey)
	if !ok {
		return
	}
	for _, cl := range hc.calls {
		callerID := findEnclosingFunc(hc.funcRanges, cl.line)
		if callerID == "" {
			continue
		}
		if emitCDynamicCall(em, cl, callerID, src) {
			continue
		}
		toNode := basetypes.ToNode{Name: cl.name, Language: basetypes.LanguageC, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: cl.argCount}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: cl.line}))
	}
}
