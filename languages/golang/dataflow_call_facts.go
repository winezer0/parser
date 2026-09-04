package golang

import "github.com/winezer0/parser/tsemitter"

import "github.com/winezer0/parser/basetypes"

// emitCallArgument emits one argument edge for a complex-flow call.
func (w *goFlowWalker) emitCallArgument(source string, callee basetypes.ToNode, line, position int, classification basetypes.TargetClassification, cs callSemantics, queryKey string, statementCall bool) {
	edge := w.em.Edge(tsemitter.EdgeSpec{From: source, To: callee, Kind: basetypes.EdgeArgOf, Line: line})
	classification.ApplyToEdge(edge)
	edge.Origin = basetypes.OriginASTInferred
	edge.Meta = goCallArgumentMeta(cs, queryKey, statementCall)
	edge.Meta[basetypes.MetaArgPosition] = position
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

// goCallArgumentMeta creates semantic metadata for argument facts and edges.
func goCallArgumentMeta(cs callSemantics, queryKey string, statementCall bool) map[string]any {
	meta := map[string]any{}
	if cs.category == "" || !statementCall {
		return meta
	}
	meta[basetypes.MetaSemanticCategory] = cs.category
	meta[basetypes.MetaHelper] = cs.helper
	if queryKey != "" {
		meta[basetypes.MetaQueryKey] = queryKey
	}
	return meta
}

// emitReturnsTo records call results assigned to local targets.
func (w *goFlowWalker) emitReturnsTo(calleeText string, lhsLocals []string, line int, cs callSemantics, queryKey string) {
	for i, lhs := range lhsLocals {
		if lhs == "" {
			continue
		}
		toNode := basetypes.ToNode{ID: lhs, IsResolved: true}
		edge := w.em.Edge(tsemitter.EdgeSpec{From: calleeText, To: toNode, Kind: basetypes.EdgeReturnsTo, Line: line})
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = map[string]any{
			basetypes.MetaReturnsToCall: true, basetypes.MetaCallLine: line,
			basetypes.MetaReturnPosition: i, basetypes.MetaCalleeTarget: calleeText,
		}
		applyGoSemanticMeta(edge.Meta, basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper, QueryKey: queryKey})
		w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	}
}
