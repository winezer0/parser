package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

func (w *goFlowWalker) emitValueFlow(src, dst string, line int) {
	if src == "" || dst == "" || src == dst {
		return
	}
	if !strings.Contains(src, "::") && !strings.Contains(src, "#") {
		return
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: src, To: basetypes.ToNode{ID: dst, IsResolved: true},
		Kind: basetypes.EdgeValueFlow, Line: line,
	})
	edge.Origin = basetypes.OriginASTResolved
	w.em.Result.AddEdge(edge)
}

func (w *goFlowWalker) importPathFor(name string) string {
	if name == "" || w.imports == nil {
		return ""
	}
	return w.imports[name]
}

func (w *goFlowWalker) calleeRefClassification(call *tsitter.Node) basetypes.TargetClassification {
	if call == nil {
		return basetypes.TargetClassification{}
	}
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return basetypes.TargetClassification{}
	}
	switch fn.Type() {
	case "identifier", "generic_function":
		return basetypes.UnresolvedTargetClassification()
	case "selector_expression":
		recv := fn.ChildByFieldName("operand")
		if recv != nil && recv.Type() == "identifier" {
			if importPath := w.importPathFor(recv.Content(w.src)); importPath != "" {
				return basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
			}
		}
		return basetypes.UnresolvedTargetClassification()
	}
	return basetypes.TargetClassification{}
}
