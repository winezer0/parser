package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// handleReturnStatement processes return statements as intra-function value flow.
// Direction: From=return value source -> To=function(owner).
func (w *tsFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil && node.NamedChildCount() > 0 {
		expr = node.NamedChild(0)
	}
	if expr != nil {
		w.handleReturnExpression(expr)
	}
}

// handleReturnExpression emits flow for each reachable operand of a return.
func (w *tsFlowWalker) handleReturnExpression(expr *sitter.Node) {
	if expr == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	for _, branch := range tsReturnValueBranches(expr, w.src) {
		if call := tsUnderlyingCallExpression(branch); call != nil {
			w.recordTSCallResult(call, w.ownerID, line)
			continue
		}
		for _, srcID := range w.returnSources(branch) {
			w.emitReturnSource(srcID, basetypes.EdgeValueFlow, branch)
		}
	}
}

// tsReturnCallExpressions returns calls that can supply a selected value.
func tsReturnCallExpressions(node *sitter.Node, src []byte) []*sitter.Node {
	var calls []*sitter.Node
	for _, branch := range tsReturnValueBranches(node, src) {
		if call := tsUnderlyingCallExpression(branch); call != nil {
			calls = append(calls, call)
		}
	}
	return calls
}

// tsReturnValueBranches unwraps value wrappers and splits selecting expressions.
func tsReturnValueBranches(node *sitter.Node, src []byte) []*sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "parenthesized_expression", "await_expression", "non_null_expression", "yield_expression", "instantiation_expression":
		if node.NamedChildCount() > 0 {
			return tsReturnValueBranches(node.NamedChild(0), src)
		}
	case "as_expression", "satisfies_expression", "type_assertion":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Type() != "type" && child.Type() != "type_arguments" {
				return tsReturnValueBranches(child, src)
			}
		}
	case "ternary_expression", "conditional_expression":
		branches := tsReturnValueBranches(node.ChildByFieldName("consequence"), src)
		return append(branches, tsReturnValueBranches(node.ChildByFieldName("alternative"), src)...)
	case "sequence_expression":
		if count := node.NamedChildCount(); count > 0 {
			return tsReturnValueBranches(node.NamedChild(int(count)-1), src)
		}
	case "binary_expression":
		operator := node.ChildByFieldName("operator")
		if operator != nil && tsLogicalReturnOperator(strings.TrimSpace(operator.Content(src))) {
			branches := tsReturnValueBranches(node.ChildByFieldName("left"), src)
			return append(branches, tsReturnValueBranches(node.ChildByFieldName("right"), src)...)
		}
	}
	return []*sitter.Node{node}
}

// tsLogicalReturnOperator reports operators that select an operand as their result.
func tsLogicalReturnOperator(operator string) bool {
	return operator == "??" || operator == "&&" || operator == "||"
}

// emitReturnSource collects or emits one return source edge.
func (w *tsFlowWalker) emitReturnSource(srcID string, kind basetypes.EdgeKind, node *sitter.Node) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if srcID == "" {
		return
	}
	if w.mode == tsFlowBase {
		if w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind})
		}
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: kind, SourceFile: w.filePath, Line: line, SourceCol: col}))
}

// returnSources preserves the callable target for return call().field and similar expressions.
func (w *tsFlowWalker) returnSources(node *sitter.Node) []string {
	call := tsUnderlyingCallExpression(node)
	if call == nil {
		return w.flowSources(node)
	}
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return w.flowSources(node)
	}
	callee := tsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return w.flowSources(node)
	}
	return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false})}
}

// needsCallResultEdge lets standalone FullValueFlow emit returns omitted by BaseValueFlow.
func (w *tsFlowWalker) needsCallResultEdge() bool {
	return w.mode == tsFlowBase || w.mode == tsFlowFull && (w.facts == nil || !w.facts.Collected)
}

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
func (w *tsFlowWalker) emitTSAssignment(source, target string, node *sitter.Node) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == tsFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col})
		}
		return
	}
	w.emitValueFlow(source, target, line, col)
}

// recordTSCallResult records a call result target for BaseValueFlow materialization.
func (w *tsFlowWalker) recordTSCallResult(node *sitter.Node, target string, line int) {
	if target == "" {
		return
	}
	call := tsUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	w.refineTSCallReceiver(call)
	if w.mode == tsFlowFull && w.facts != nil && w.facts.Collected {
		return
	}
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := w.tsCallOccurrenceTarget(call, functionNode)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	line = basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(callee), CalleeNode: callee, CallLine: line, CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), BaseComplete: true}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, call)
	fact.ResultFacts = []basetypes.CallResultFact{{Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCallResultAwaited: callsyntax.CallResultAwaited(call)}}}
	if w.mode == tsFlowFull {
		materializeTSCallFact(fact, w.em)
	} else if w.facts != nil {
		w.facts.AddCall(fact)
	}
}

func (w *tsFlowWalker) resolveTSFlowCallTarget(functionNode *sitter.Node) basetypes.ToNode {
	if functionNode != nil && functionNode.Type() == "member_expression" {
		object := functionNode.ChildByFieldName("object")
		property := functionNode.ChildByFieldName("property")
		receiver, method := w.resolveExprType(object), ""
		if property != nil {
			method = property.Content(w.src)
		}
		for _, node := range w.em.Result.Nodes {
			if node != nil && node.Kind == basetypes.KindMethod && node.Name == method && node.TypeName == receiver {
				return node.IdentityTarget()
			}
		}
	}
	return tsCallTarget(functionNode, w.src)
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
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: fact.Kind, Line: fact.Line, SourceCol: fact.SourceCol})
		em.Result.AddEdge(edge)
	}
	for _, fact := range facts.Calls {
		materializeTSCallFact(fact, em)
	}
}

// materializeTSCallFact emits call bindings identically in both value-flow stages.
func materializeTSCallFact(fact basetypes.CallFact, em *tsemitter.NodeEmitter) {
	for _, argument := range fact.ArgumentFacts {
		edge := em.Edge(tsemitter.EdgeSpec{
			From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol,
			Meta: fact.ArgumentMetadata(argument),
		})
		em.Result.AddEdge(edge)
	}
	for _, result := range fact.ResultFacts {
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Callee, To: em.Result.EndpointIdentity(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: fact.ResultMetadata(result)})
		em.Result.AddEdge(edge)
	}
}

// emitTSFactValueFlow emits one collected TypeScript value-flow fact.
func emitTSFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, SourceCol: fact.SourceCol, Meta: cloneTSFactMeta(fact.Meta)})
	em.Result.AddEdge(edge)
}

// cloneTSFactMeta copies optional fact metadata before edge emission.
func cloneTSFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
