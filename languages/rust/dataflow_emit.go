package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

func rsScopedIdentifierName(node *tsitter.Node, src []byte) string {
	nameNode := node.ChildByFieldName("name")
	if nameNode != nil {
		return strings.TrimSpace(nameNode.Content(src))
	}
	return ""
}

func rsNodeContent(node *tsitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	return strings.TrimSpace(node.Content(src))
}

func (w *rsFlowWalker) ensureRsLocalNode(name string, line, col int) string {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, IsResolved: false}, w.em.ContextSnapshot())
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	node := w.em.Node(tsemitter.NodeSpec{
		ID: id, Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguageRust,
		StartCol: col, EndCol: col + len(name),
	})
	w.em.Result.AddNode(node)
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: basetypes.ToNode{ID: w.ownerID, IsResolved: true},
		Kind: basetypes.EdgeMemberOf, Line: line,
	})
	w.em.Result.AddEdge(edge)
	return id
}

func (w *rsFlowWalker) emitRsValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: basetypes.ToNode{ID: toID, IsResolved: true},
		Kind: basetypes.EdgeValueFlow, Line: line,
	})
	w.em.Result.AddEdge(edge)
}

func (w *rsFlowWalker) handleRsReturnsToExpr(node *tsitter.Node, localID string, line int) {
	if node == nil || localID == "" || node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: basetypes.ToNodeIDWithContext(calleeNode, w.em.ContextSnapshot()),
		To:   basetypes.ToNode{ID: localID, IsResolved: true},
		Kind: basetypes.EdgeReturnsTo, Line: line, Meta: map[string]any{basetypes.MetaCalleeTarget: callee},
	})
	w.em.Result.AddEdge(edge)
}

func dedupeRsStrings(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, s := range list {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
