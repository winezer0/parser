package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// isJSBaseSource reports whether an expression is handled by BaseValueFlow.
func isJSBaseSource(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression", "number", "string", "true", "false", "null":
		return true
	case "parenthesized_expression":
		if node.NamedChildCount() == 0 {
			return false
		}
		return isJSBaseSource(node.NamedChild(0))
	default:
		return false
	}
}

// emitJSAssignment collects or emits a direct JavaScript value binding.
func (w *jsFlowWalker) emitJSAssignment(source, target string, line int) {
	if w.mode == jsFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitValueFlow(source, target, line)
}

// recordJSCallResult records a call result target for BaseValueFlow materialization.
func (w *jsFlowWalker) recordJSCallResult(node *sitter.Node, target string, line int) {
	if w.mode != jsFlowBase || w.facts == nil || target == "" {
		return
	}
	call := jsUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := jsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: basetypes.ToNodeIDWithContext(callee, w.em.Context), CalleeNode: callee, CallLine: line, BaseComplete: true}
	fact.ResultFacts = []basetypes.CallResultFact{{Target: target, Position: 0}}
	w.facts.AddCall(fact)
}

// materializeJSBaseFacts emits JavaScript basic edges from collected facts.
func materializeJSBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		emitJSFactValueFlow(fact, em)
	}
	for _, fact := range facts.Returns {
		if fact.Kind == basetypes.EdgeReturnsTo {
			emitJSFactReturn(fact, em)
			continue
		}
		emitJSFactValueFlow(basetypes.AssignmentFact{Source: fact.Source, Target: fact.Target, Line: fact.Line, Meta: fact.Meta}, em)
	}
	for _, fact := range facts.Calls {
		for _, argument := range fact.ArgumentFacts {
			edge := em.Edge(tsemitter.EdgeSpec{From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine})
			edge.Meta = cloneJSFactMeta(argument.Meta)
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		for _, result := range fact.ResultFacts {
			toNode := basetypes.ToNodeFromID(result.Target)
			edge := em.Edge(tsemitter.EdgeSpec{From: fact.Callee, To: toNode, Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine})
			edge.Meta = map[string]any{basetypes.MetaCalleeTarget: fact.Callee}
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}

// emitJSFactValueFlow emits one collected JavaScript value-flow fact.
func emitJSFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line})
	edge.Meta = cloneJSFactMeta(fact.Meta)
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// emitJSFactReturn emits a collected direct return fact.
func emitJSFactReturn(fact basetypes.ReturnFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.Line})
	edge.Meta = cloneJSFactMeta(fact.Meta)
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// cloneJSFactMeta copies optional fact metadata before edge emission.
func cloneJSFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
