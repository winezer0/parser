package golang

import "github.com/winezer0/parser/tsemitter"

import "github.com/winezer0/parser/basetypes"

// emitCallArgument emits one argument edge for a complex-flow call.
func (w *goFlowWalker) emitCallArgument(source string, callee basetypes.ToNode, line, position int, classification basetypes.TargetClassification, cs callSemantics, queryKey string, statementCall bool) {
	meta := goCallArgumentMeta(cs, queryKey, statementCall)
	meta[basetypes.MetaArgIndex] = basetypes.ParameterIndexFromZeroBased(position)
	meta[basetypes.MetaCallerCallable] = w.ownerID
	edge := w.em.Edge(tsemitter.EdgeSpec{
		From: source, To: callee, Kind: basetypes.EdgeArgOf, Line: line,

		Origin: basetypes.OriginASTInferred, Meta: meta, Classification: basetypes.TargetClassification{

			// goCallArgumentMeta creates semantic metadata for argument facts and edges.
			ModuleClass: classification.ModuleClass, State: classification.State, Relation: classification.Relation, Evidence: classification.Evidence, Boundary: classification.Boundary},
	})
	w.em.Result.AddEdge(edge)
}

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
		meta := map[string]any{
			basetypes.MetaReturnsToCall: true, basetypes.MetaCallLine: line,
			basetypes.MetaReturnPosition: i, basetypes.MetaCalleeTarget: calleeText,
			basetypes.MetaCallerCallable: w.ownerID,
		}
		applyGoSemanticMeta(meta, basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper, QueryKey: queryKey})
		edge := w.em.Edge(tsemitter.EdgeSpec{From: calleeText, To: toNode, Kind: basetypes.EdgeReturnsTo, Line: line, Origin: basetypes.OriginASTInferred, Meta: meta})
		w.em.Result.AddEdge(edge)
	}
}
