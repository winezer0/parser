package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func jsParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier":
		return strings.TrimSpace(node.Content(src))
	case "assignment_pattern", "object_assignment_pattern":
		return jsParamName(node.ChildByFieldName("left"), src)
	case "rest_pattern":
		if node.NamedChildCount() > 0 {
			if name := jsParamName(node.NamedChild(0), src); name != "" {
				return "..." + name
			}
		}
	}
	return ""
}

func jsParamNodeID(name string, pos int, filePath string, line, col int, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: basetypes.ParameterIndexFromZeroBased(pos), FilePath: filePath, StartLine: line, StartCol: col, IsResolved: false})
}

func jsLocalNodeID(name string, line, col int, filePath string, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: filePath, IsResolved: false})
}

func jsIsPatternNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "array_pattern", "object_pattern", "pair_pattern", "object_assignment_pattern", "assignment_pattern", "shorthand_property_identifier_pattern":
		return true
	default:
		return false
	}
}

func jsIsMemberLikeAccess(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "member_expression":
		return node.ChildByFieldName("object") != nil && node.ChildByFieldName("property") != nil
	case "subscript_expression":
		return node.ChildByFieldName("object") != nil && node.ChildByFieldName("index") != nil
	default:
		return false
	}
}

func jsUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "call_expression":
		return node
	case "parenthesized_expression", "await_expression", "yield_expression":
		if node.NamedChildCount() > 0 {
			return jsUnderlyingCallExpression(node.NamedChild(0))
		}
	case "member_expression", "subscript_expression":
		return jsUnderlyingCallExpression(node.ChildByFieldName("object"))
	}
	return nil
}

// jsReturnCallExpressions returns every call that can supply a return value.
// A conditional return may have more than one call source; preserving all of
// them keeps returns_to directional instead of collapsing the result into a
// generic value_flow edge.
func jsReturnCallExpressions(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "call_expression":
		return []*sitter.Node{node}
	case "parenthesized_expression", "await_expression", "yield_expression":
		if node.NamedChildCount() > 0 {
			return jsReturnCallExpressions(node.NamedChild(0))
		}
	case "member_expression", "subscript_expression":
		return jsReturnCallExpressions(node.ChildByFieldName("object"))
	case "ternary_expression", "conditional_expression":
		var calls []*sitter.Node
		calls = append(calls, jsReturnCallExpressions(node.ChildByFieldName("consequence"))...)
		calls = append(calls, jsReturnCallExpressions(node.ChildByFieldName("alternative"))...)
		return calls
	}
	return nil
}

func jsCallTarget(node *sitter.Node, src []byte) basetypes.ToNode {
	if node == nil {
		return basetypes.ToNode{}
	}
	name := strings.TrimSpace(node.Content(src))
	if name == "" {
		return basetypes.ToNode{}
	}
	return basetypes.ToNode{ID: "[" + name + "]", Name: name, IsResolved: true}
}

func dedupeStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// isJSBaseSource reports whether BaseValueFlow handles an expression directly.
func isJSBaseSource(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression", "number", "string", "true", "false", "null":
		return true
	case "parenthesized_expression":
		return node.NamedChildCount() > 0 && isJSBaseSource(node.NamedChild(0))
	default:
		return false
	}
}

// emitJSAssignment records a direct binding in base mode or emits full value flow.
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
	if target == "" {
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
	if w.mode == jsFlowFull {
		if w.facts != nil && w.facts.Collected {
			return
		}
		meta := map[string]any{basetypes.MetaCalleeTarget: w.em.ToNodeID(callee), basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaReturnPosition: 0}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: w.em.ToNodeID(callee), To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeReturnsTo, Line: line, SourceNode: call, Meta: meta}))
		return
	}
	if w.facts == nil {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(callee), CalleeNode: callee, CallLine: line, CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), BaseComplete: true}
	semantic := classifyJSRequestCall(functionNode, w.src)
	fact.Semantic = basetypes.FlowSemanticFact{Category: semantic.category, Helper: semantic.helper}
	fact.ResultFacts = []basetypes.CallResultFact{{Target: target, Position: 0}}
	w.facts.AddCall(fact)
}

// resolveJSFlowCallTarget resolves a method target from receiver type evidence.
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

// materializeJSBaseFacts emits base-mode JavaScript flow edges from collected facts.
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

// emitJSFactValueFlow emits one collected assignment fact.
func emitJSFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, Meta: cloneJSFactMeta(fact.Meta)})
	em.Result.AddEdge(edge)
}

// emitJSFactReturn emits one collected direct return fact.
func emitJSFactReturn(fact basetypes.ReturnFact, em *tsemitter.NodeEmitter) {
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.Line, Meta: cloneJSFactMeta(fact.Meta)})
	em.Result.AddEdge(edge)
}

// cloneJSFactMeta isolates metadata before edge emission.
func cloneJSFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
