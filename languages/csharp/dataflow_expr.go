package csharp

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *csFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append(w.selectedFlowSources(node, name), w.csOpaqueContentReads(node)...)
	case "member_access_expression":
		if access, ok := w.memberLocation(node); ok {
			return []string{w.locationValues().Read(access)}
		}
		id, _ := w.resolveFieldAccess(node)
		if id != "" {
			return []string{id}
		}
	case "parenthesized_expression", "await_expression", "conditional_access_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "cast_expression":
		return w.exprSources(node.ChildByFieldName("value"))
	case "as_expression", "is_expression":
		return w.exprSources(node.ChildByFieldName("left"))
	case "invocation_expression":
		callee := w.csFlowCallTarget(node)
		if callee.Name != "" || callee.Method != "" || callee.ID != "" {
			return []string{w.em.ToNodeID(callee)}
		}
	case "object_creation_expression":
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindType, Name: normalizeCSharpTypeName(typeNode.Content(w.src)), TypeName: normalizeCSharpTypeName(typeNode.Content(w.src)), IsResolved: false})}
		}
	case operationSyntaxElementAccessExpression:
		if access, ok := w.memberLocation(node); ok {
			return append([]string{w.locationValues().Read(access)}, w.csOpaqueContentReads(node.ChildByFieldName("expression"))...)
		}
		expr := node.ChildByFieldName("expression")
		if expr != nil {
			return w.exprSources(expr)
		}
	case "binary_expression", "is_pattern_expression":
		return w.childExprSources(node)
	case "conditional_expression":
		var sources []string
		if con := node.ChildByFieldName("consequence"); con != nil {
			sources = append(sources, w.exprSources(con)...)
		}
		if alt := node.ChildByFieldName("alternative"); alt != nil {
			sources = append(sources, w.exprSources(alt)...)
		}
		return dedupeStrings(sources)
	case "switch_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			arm := node.NamedChild(i)
			if arm == nil || arm.Type() != "switch_expression_arm" || arm.NamedChildCount() == 0 {
				continue
			}
			sources = append(sources, w.exprSources(arm.NamedChild(int(arm.NamedChildCount())-1))...)
		}
		return dedupeStrings(sources)
	case "prefix_unary_expression", "postfix_unary_expression":
		arg := node.NamedChild(0)
		if arg != nil {
			return w.exprSources(arg)
		}
	case "spread_element":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "interpolated_string_expression":
		return w.childExprSources(node)
	case "interpolation":
		return w.childExprSources(node)
	case "initializer_expression":
		return w.childExprSources(node)
	case "integer_literal", "real_literal", "string_literal", "character_literal":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageCSharp, IsResolved: false})}
	case "boolean_literal":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageCSharp, IsResolved: false})}
	case "null_literal":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "null", Language: basetypes.LanguageCSharp, IsResolved: false})}
	case "predefined_type":
		return nil
	}
	return w.childExprSources(node)
}

// childExprSources combines value sources from ordinary child expressions.
func (w *csFlowWalker) childExprSources(node *sitter.Node) []string {
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

// simpleExprSources returns only direct sources supported by BaseValueFlow.
func (w *csFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "integer_literal", "real_literal", "string_literal", "character_literal", "boolean_literal", "null_literal":
		return w.exprSources(node)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *csFlowWalker) flowSources(node *sitter.Node) []string {
	if node != nil && (node.Type() == csLocationLambda || node.Type() == csLocationAnonymous) {
		return nil
	}
	if w.mode == csFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == csFlowFull && w.facts != nil && w.facts.Collected && len(w.simpleExprSources(node)) > 0 {
		return w.csOpaqueContentReads(node)
	}
	return w.exprSources(node)
}

// emitCSAssignment records or emits a direct C# assignment.
func (w *csFlowWalker) emitCSAssignment(source, target string, node *sitter.Node, candidate bool) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == csFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col, Meta: csIndexedCandidateMeta(candidate)})
		}
		return
	}
	w.emitValueFlow(source, target, line, col, candidate)
}

func csIndexedCandidateMeta(candidate bool) map[string]any {
	if candidate {
		return map[string]any{basetypes.MetaCandidate: true}
	}
	return nil
}

const csAwaitExpression = "await_expression"
const csParenthesizedExpression = "parenthesized_expression"

// csUnderlyingCallExpression selects the actual invocation behind transparent wrappers.
func csUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	for node != nil {
		switch node.Type() {
		case csLocationInvocation:
			return node
		case csAwaitExpression, csParenthesizedExpression:
			node = node.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}

// recordCSCallResult records a direct C# call-result binding.
func (w *csFlowWalker) recordCSCallResult(node *sitter.Node, target string, line int) {
	if w.recordCSConstruction(node, target) {
		return
	}
	if node == nil || target == "" {
		return
	}
	call := csUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	w.refineCSCallReceiver(call)
	calleeNode := w.csFlowCallTarget(call)
	if calleeNode.Name == "" && calleeNode.ID == "" && calleeNode.Method == "" {
		return
	}
	calleeID := w.em.ToNodeID(calleeNode)
	line = basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	meta := map[string]any{basetypes.MetaCalleeTarget: calleeID, basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaReturnsToCall: true, basetypes.MetaCallLine: line, basetypes.MetaReturnPosition: 0}
	meta[basetypes.MetaCallResultAwaited] = endpoints.CallResultAwaited(call)
	if w.mode != csFlowBase {
		if w.facts == nil || !w.facts.Collected {
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: calleeID, To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeReturnsTo, Line: line, SourceCol: col, Meta: meta}))
		}
		return
	}
	if w.facts == nil {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: meta}}}
	if args := call.ChildByFieldName("arguments"); args != nil {
		for i := 0; i < int(args.NamedChildCount()); i++ {
			if w.uncertainStorageArgument(csArgumentExpression(args.NamedChild(i))) != "" {
				fact.BaseComplete = false
			}
			for _, source := range w.flowSources(csArgumentExpression(args.NamedChild(i))) {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: source, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}})
			}
		}
	}
	w.facts.AddCall(fact)
}

type csCallTargetInfo struct {
	Name string
}

// csCallTarget shares callable-name interpretation with structural calls.
func csCallTarget(node *sitter.Node, src []byte) csCallTargetInfo {
	return csCallTargetInfo{Name: buildCSharpDeferredCall(node, src).name}
}
func (w *csFlowWalker) resolveFieldAccess(node *sitter.Node) (string, string) {
	receiverType, name := w.resolveFieldReference(node)
	if receiverType == "" || name == "" {
		return "", ""
	}
	field := w.fieldIndex[receiverType+"::"+name]
	if field.id != "" {
		return field.id, receiverType
	}
	return "", ""
}

func (w *csFlowWalker) resolveFieldReference(node *sitter.Node) (string, string) {
	if node == nil || node.Type() != "member_access_expression" {
		return "", ""
	}
	receiverNode := node.ChildByFieldName("expression")
	nameNode := node.ChildByFieldName("name")
	if receiverNode == nil || nameNode == nil {
		return "", ""
	}
	receiverType := w.resolveExprType(receiverNode)
	if receiverType == "" {
		return "", ""
	}
	name := strings.TrimSpace(nameNode.Content(w.src))
	return receiverType, name
}

func (w *csFlowWalker) resolveExprType(node *sitter.Node) string {
	if context, production := w.lexicalContext(); production {
		return context.valueType(node)
	}
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "this", "base":
		return w.ownerReceiver
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		if name == "" {
			return ""
		}
		if typeName := w.scope.types[name]; typeName != "" {
			return typeName
		}
		return ""
	case "member_access_expression":
		receiverType, name := w.resolveFieldReference(node)
		if receiverType == "" || name == "" {
			return ""
		}
		return w.fieldIndex[receiverType+"::"+name].fieldType
	case "invocation_expression":
		return w.inferReturnType(node)
	case "object_creation_expression":
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			return normalizeCSharpTypeName(typeNode.Content(w.src))
		}
	case "cast_expression", "as_expression":
		field := "type"
		if node.Type() == "as_expression" {
			field = "right"
		}
		if typeNode := node.ChildByFieldName(field); typeNode != nil {
			return normalizeCSharpTypeName(typeNode.Content(w.src))
		}
	}
	return ""
}

func (w *csFlowWalker) inferReturnType(node *sitter.Node) string {
	if node == nil || node.Type() != "invocation_expression" {
		return ""
	}
	callee := csCallTarget(node, w.src)
	if callee.Name == "" {
		return ""
	}
	methods := w.methodInfoIndex
	function := node.ChildByFieldName("function")
	receiverNode, _ := csharpCallMemberParts(function)
	if receiverNode == nil {
		recv := w.ownerReceiver
		if recv != "" {
			if m := methods[recv+"::"+callee.Name]; m.returnType != "" {
				return m.returnType
			}
		}
		return ""
	}
	receiverType := w.resolveExprType(receiverNode)
	if receiverType == "" {
		return ""
	}
	if m := methods[receiverType+"::"+callee.Name]; m.returnType != "" {
		return m.returnType
	}
	return ""
}

func (w *csFlowWalker) ensureParamNode(paramID, name string, line, col int) {
	for _, node := range w.em.Result.Nodes {
		if node.ID == paramID {
			return
		}
	}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name),
		Language: basetypes.LanguageCSharp,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: paramID, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeParamOf, Line: line}))
}

func (w *csFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := csLocalNodeID(name, line, col, w.filePath, w.em)
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name),
		Language: basetypes.LanguageCSharp, Meta: map[string]any{basetypes.MetaLexicalDeclaration: fmt.Sprintf("%d:%d", line, col)},
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeMemberOf, Line: line}))
	return id
}

func (w *csFlowWalker) emitValueFlow(fromID, toID string, line, col int, candidates ...bool) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	candidate := len(candidates) > 0 && candidates[0]
	edge := w.em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line, SourceCol: col, Meta: csIndexedCandidateMeta(candidate)})
	w.em.Result.AddEdge(edge)
}

func csLocalNodeID(name string, line, col int, filePath string, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: filePath, IsResolved: false})
}

func dedupeStrings(list []string) []string {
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
