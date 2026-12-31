package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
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
func (w *pyFlowWalker) emitPyAssignment(source, target string, node *sitter.Node) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == pyFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col})
		}
		return
	}
	w.emitValueFlow(source, target, line, col)
}

// pyCallEndpoint reuses structural call identity before falling back for unmodeled calls.
func (w *pyFlowWalker) pyCallEndpoint(node *sitter.Node) basetypes.ToNode {
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	for _, edge := range w.em.Result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == w.ownerID && edge.Line == line && edge.SourceCol == col {
			if span, ok := basetypes.CallSourceSpanFromMeta(edge.Meta); ok && (span.StartByte != node.StartByte() || span.EndByte != node.EndByte()) {
				continue
			}
			return w.em.Result.EdgeTargetIdentity(edge)
		}
	}
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: w.pyCallExprTarget(node), Language: basetypes.LanguagePython, IsResolved: false}
}

const pyAwaitExpression = "await"
const pyParenthesizedExpression = "parenthesized_expression"

// pyUnderlyingCallExpression selects the actual call behind transparent await wrappers.
func pyUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	for node != nil {
		switch node.Type() {
		case operationSyntaxCall:
			return node
		case pyAwaitExpression, pyParenthesizedExpression:
			node = node.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}

// recordPyCallResult records Python's callee-to-local call-result relationship.
func (w *pyFlowWalker) recordPyCallResult(node *sitter.Node, target string, line int) {
	node = pyUnderlyingCallExpression(node)
	if node == nil {
		return
	}
	awaited := callsyntax.CallResultAwaited(node)
	w.refinePyCallReceiver(node)
	callee := w.pyCallExprTarget(node)
	if callee == "" {
		return
	}
	calleeNode := w.pyCallEndpoint(node)
	calleeID := w.em.ToNodeID(calleeNode)
	line = basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, CallCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BaseComplete: true}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, node)
	if functionNode := node.ChildByFieldName("function"); functionNode != nil {
		semantic := classifyPythonCall(functionNode, w.src)
		fact.Semantic = basetypes.FlowSemanticFact{Category: semantic.category, Helper: semantic.helper, QueryKey: semantic.queryKey}
	}
	fact.ResultFacts = []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{
		basetypes.MetaCalleeTarget:      callee,
		basetypes.MetaCallResultAwaited: awaited,
	}}}
	if w.mode == pyFlowFull {
		materializePyCallFact(fact, w.em)
	} else if w.facts != nil {
		w.facts.AddCall(fact)
	}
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
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: fact.Kind, Line: fact.Line, SourceCol: fact.SourceCol})
		em.Result.AddEdge(edge)
	}
	for _, fact := range facts.Calls {
		materializePyCallFact(fact, em)
	}
}

// materializePyCallFact emits argument and result bindings through one authority.
func materializePyCallFact(fact basetypes.CallFact, em *tsemitter.NodeEmitter) {
	for _, argument := range fact.ArgumentFacts {
		meta := fact.ArgumentMetadata(argument)
		edge := em.Edge(tsemitter.EdgeSpec{
			From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol,
			Meta: meta,
		})
		em.Result.AddEdge(edge)
	}
	for _, result := range fact.ResultFacts {
		meta := fact.ResultMetadata(result)
		meta[basetypes.MetaReturnPosition] = result.Position
		applyPySemanticMeta(meta, fact.Semantic)
		edge := em.Edge(tsemitter.EdgeSpec{From: result.Source, To: em.Result.EndpointIdentity(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta})
		em.Result.AddEdge(edge)
	}
}

func applyPySemanticMeta(meta map[string]any, fact basetypes.FlowSemanticFact) {
	if fact.Category == "" {
		return
	}
	meta[basetypes.MetaSemanticCategory] = fact.Category
	meta[basetypes.MetaHelper] = fact.Helper
	if fact.QueryKey != "" {
		meta[basetypes.MetaQueryKey] = fact.QueryKey
	}
}

// emitPyFactValueFlow emits one collected Python value-flow fact.
func emitPyFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, SourceCol: fact.SourceCol, Meta: clonePyFactMeta(fact.Meta)})
	em.Result.AddEdge(edge)
}

// clonePyFactMeta copies optional fact metadata before edge emission.
func clonePyFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
