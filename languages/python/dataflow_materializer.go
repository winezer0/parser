package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// isPyBaseSource reports whether an expression is handled by BaseValueFlow.
func isPyBaseSource(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "attribute", "integer", "float", "string", "concatenated_string", "true", "false", "none":
		return true
	case "parenthesized_expression":
		if node.NamedChildCount() == 0 {
			return false
		}
		return isPyBaseSource(node.NamedChild(0))
	default:
		return false
	}
}

// emitPyAssignment collects or emits a direct Python value binding.
func (w *pyFlowWalker) emitPyAssignment(source, target string, line int) {
	if w.mode == pyFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitValueFlow(source, target, line)
}

// recordPyCallResult records Python's callee-to-local call-result relationship.
func (w *pyFlowWalker) recordPyCallResult(node *sitter.Node, target string, line int) {
	if w.mode != pyFlowBase || w.facts == nil || node == nil || node.Type() != "call" {
		return
	}
	callee := w.pyCallExprTarget(node)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, Language: basetypes.LanguagePython, IsResolved: false}
	calleeID := basetypes.ToNodeIDWithContext(calleeNode, w.em.Context)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, BaseComplete: true}
	fact.ResultFacts = []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: callee}}}
	w.facts.AddCall(fact)
}

// materializePyBaseFacts emits Python basic edges from collected facts.
func materializePyBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		emitPyFactValueFlow(fact, em)
	}
	for _, fact := range facts.Returns {
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: fact.Kind, Line: fact.Line})
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
	for _, fact := range facts.Calls {
		for _, argument := range fact.ArgumentFacts {
			edge := em.Edge(tsemitter.EdgeSpec{From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine})
			edge.Meta = clonePyFactMeta(argument.Meta)
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		for _, result := range fact.ResultFacts {
			edge := em.Edge(tsemitter.EdgeSpec{From: result.Source, To: basetypes.ToNodeFromID(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine})
			edge.Meta = clonePyFactMeta(result.Meta)
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}

// emitPyFactValueFlow emits one collected Python value-flow fact.
func emitPyFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line})
	edge.Meta = clonePyFactMeta(fact.Meta)
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// clonePyFactMeta copies optional fact metadata before edge emission.
func clonePyFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
