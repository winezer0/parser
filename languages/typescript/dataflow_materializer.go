package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// isTSBaseSource reports whether an expression is handled by BaseValueFlow.
func isTSBaseSource(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression":
		return true
	case "parenthesized_expression", "await_expression", "non_null_expression":
		if node.NamedChildCount() == 0 {
			return false
		}
		return isTSBaseSource(node.NamedChild(0))
	default:
		return false
	}
}

// emitTSAssignment collects or emits a direct TypeScript value binding.
func (w *tsFlowWalker) emitTSAssignment(source, target string, line int) {
	if w.mode == tsFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitValueFlow(source, target, line)
}

// recordTSCallResult records a call result target for BaseValueFlow materialization.
func (w *tsFlowWalker) recordTSCallResult(node *sitter.Node, target string, line int) {
	if w.mode != tsFlowBase || w.facts == nil || target == "" {
		return
	}
	call := tsUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := tsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: basetypes.ToNodeIDWithContext(callee, w.em.Context), CalleeNode: callee, CallLine: line, BaseComplete: true}
	fact.ResultFacts = []basetypes.CallResultFact{{Target: target, Position: 0}}
	w.facts.AddCall(fact)
}

// materializeTSBaseFacts emits TypeScript basic edges from collected facts.
func materializeTSBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		emitTSFactValueFlow(fact, em)
	}
	for _, fact := range facts.Returns {
		edge := basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), fact.Kind, em.FilePath, fact.Line)
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
	for _, fact := range facts.Calls {
		for _, argument := range fact.ArgumentFacts {
			edge := basetypes.MakeEdge(argument.Source, fact.CalleeNode, basetypes.EdgeArgOf, em.FilePath, fact.CallLine)
			edge.Meta = cloneTSFactMeta(argument.Meta)
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		for _, result := range fact.ResultFacts {
			edge := basetypes.MakeEdge(fact.Callee, basetypes.ToNodeFromID(result.Target), basetypes.EdgeReturnsTo, em.FilePath, fact.CallLine)
			edge.Meta = map[string]any{basetypes.MetaCalleeTarget: fact.Callee}
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}

// emitTSFactValueFlow emits one collected TypeScript value-flow fact.
func emitTSFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	edge := basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), basetypes.EdgeValueFlow, em.FilePath, fact.Line)
	edge.Meta = cloneTSFactMeta(fact.Meta)
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// cloneTSFactMeta copies optional fact metadata before edge emission.
func cloneTSFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
