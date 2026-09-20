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
	callee := w.resolveJSFlowCallTarget(functionNode)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(callee), CalleeNode: callee, CallLine: line, CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), BaseComplete: true}
	semantic := classifyJSRequestCall(functionNode, w.src)
	fact.Semantic = basetypes.FlowSemanticFact{Category: semantic.category, Helper: semantic.helper}
	fact.ResultFacts = []basetypes.CallResultFact{{Target: target, Position: 0}}
	w.facts.AddCall(fact)
}

func (w *jsFlowWalker) resolveJSFlowCallTarget(functionNode *sitter.Node) basetypes.ToNode {
	if functionNode != nil && functionNode.Type() == "member_expression" {
		object := functionNode.ChildByFieldName("object")
		property := functionNode.ChildByFieldName("property")
		receiver, method := w.resolveExprType(object), ""
		if property != nil {
			method = property.Content(w.src)
		}
		for _, node := range w.em.Result.Nodes {
			if node == nil || node.Kind != basetypes.KindMethod || node.Name != method {
				continue
			}
			nodeReceiver, _ := node.Meta[basetypes.MetaReceiver].(string)
			if nodeReceiver == receiver {
				return basetypes.ToNodeFromID(node.ID)
			}
		}
	}
	return jsCallTarget(functionNode, w.src)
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
			meta := cloneJSFactMeta(argument.Meta)
			meta[basetypes.MetaCallerCallable] = fact.Caller
			edge := em.Edge(tsemitter.EdgeSpec{
				From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol,
				Meta: meta,
			})
			em.Result.AddEdge(edge)
		}
		for _, result := range fact.ResultFacts {
			toNode := basetypes.ToNodeFromID(result.Target)
			meta := map[string]any{basetypes.MetaCalleeTarget: fact.Callee, basetypes.MetaCallerCallable: fact.Caller, basetypes.MetaReturnPosition: result.Position}
			if fact.Semantic.Category != "" {
				meta[basetypes.MetaSemanticCategory] = fact.Semantic.Category
				meta[basetypes.MetaHelper] = fact.Semantic.Helper
			}
			edge := em.Edge(tsemitter.EdgeSpec{From: fact.Callee, To: toNode, Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta})
			em.Result.AddEdge(edge)
		}
	}
}

// emitJSFactValueFlow emits one collected JavaScript value-flow fact.
func emitJSFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, Meta: cloneJSFactMeta(fact.Meta)})
	em.Result.AddEdge(edge)
}

// emitJSFactReturn emits a collected direct return fact.
func emitJSFactReturn(fact basetypes.ReturnFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.Line, Meta: cloneJSFactMeta(fact.Meta)})
	em.Result.AddEdge(edge)
}

// cloneJSFactMeta copies optional fact metadata before edge emission.
func cloneJSFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
