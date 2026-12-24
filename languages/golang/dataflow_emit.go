package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

func (w *goFlowWalker) emitValueFlow(src, dst string, line, col int, candidate ...bool) {
	if src == "" || dst == "" || src == dst {
		return
	}
	if !strings.Contains(src, "::") && !strings.Contains(src, "#") {
		return
	}
	uncertain := len(candidate) > 0 && candidate[0]
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: src, To: basetypes.ToNode{ID: dst, IsResolved: true},
		Kind: basetypes.EdgeValueFlow, Line: line, SourceCol: col, Origin: basetypes.OriginASTResolved, Meta: goIndexedCandidateMeta(uncertain)})

	w.em.Result.AddEdge(edge)
}

func (w *goFlowWalker) importPathFor(use *tsitter.Node) string {
	if use == nil || w.imports == nil {
		return ""
	}
	name := use.Content(w.src)
	if w.em != nil && w.em.Result != nil && w.em.Result.LexicalIndex != nil && goImportAliasShadowedAt(use, w.em.Result.LexicalIndex, name) {
		return ""
	}
	return w.imports[name]
}

func (w *goFlowWalker) calleeRefClassification(call *tsitter.Node) basetypes.TargetClassification {
	if call == nil {
		return basetypes.TargetClassification{}
	}
	fn := goCallableBase(call.ChildByFieldName("function"))
	if fn == nil {
		return basetypes.TargetClassification{}
	}
	switch fn.Type() {
	case "identifier", "type_identifier":
		return basetypes.UnresolvedTargetClassification()
	case "selector_expression", "qualified_type":
		recv := fn.ChildByFieldName("operand")
		if fn.Type() == "qualified_type" {
			recv = fn.ChildByFieldName("package")
		}
		if recv != nil && (recv.Type() == "identifier" || recv.Type() == "package_identifier") {
			if importPath := w.importPathFor(recv); importPath != "" {
				return basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
			}
		}
		return basetypes.UnresolvedTargetClassification()
	}
	return basetypes.TargetClassification{}
}

// goCallableBase unwraps only syntax that preserves the identity of a called function.
func goCallableBase(node *tsitter.Node) *tsitter.Node {
	for node != nil {
		switch node.Type() {
		case "parenthesized_expression":
			node = node.NamedChild(0)
		case "type_instantiation_expression":
			node = node.ChildByFieldName("type")
		default:
			return node
		}
	}
	return nil
}
