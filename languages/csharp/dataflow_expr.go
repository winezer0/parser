package csharp

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *csFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case "member_access_expression":
		id, _ := w.resolveFieldAccess(node)
		if id != "" {
			return []string{id}
		}
	case "parenthesized_expression", "await_expression", "conditional_access_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "cast_expression", "as_expression", "is_expression":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "type", "type_arguments":
				continue
			default:
				return w.exprSources(child)
			}
		}
	case "invocation_expression":
		callee := csCallTarget(node, w.src)
		if callee.Name != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}, w.em.Context)}
		}
	case "object_creation_expression":
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: normalizeCSharpTypeName(typeNode.Content(w.src)), TypeName: normalizeCSharpTypeName(typeNode.Content(w.src)), IsResolved: false}, w.em.Context)}
		}
	case "element_access_expression":
		expr := node.ChildByFieldName("expression")
		if expr != nil {
			return w.exprSources(expr)
		}
	case "binary_expression", "is_pattern_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "ternary_expression":
		var sources []string
		if con := node.ChildByFieldName("consequence"); con != nil {
			sources = append(sources, w.exprSources(con)...)
		}
		if alt := node.ChildByFieldName("alternative"); alt != nil {
			sources = append(sources, w.exprSources(alt)...)
		}
		return dedupeStrings(sources)
	case "prefix_unary_expression", "postfix_unary_expression":
		arg := node.ChildByFieldName("operand")
		if arg != nil {
			return w.exprSources(arg)
		}
	case "spread_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "interpolated_string_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "interpolation":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "initializer_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "integer_literal", "real_literal", "string_literal", "character_literal":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageCSharp, IsResolved: false}, w.em.Context)}
	case "boolean_literal":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageCSharp, IsResolved: false}, w.em.Context)}
	case "null_literal":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "null", Language: basetypes.LanguageCSharp, IsResolved: false}, w.em.Context)}
	case "predefined_type":
		return nil
	}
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
	if w.mode == csFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == csFlowFull && len(w.simpleExprSources(node)) > 0 {
		return nil
	}
	return w.exprSources(node)
}

// emitCSAssignment records or emits a direct C# assignment.
func (w *csFlowWalker) emitCSAssignment(source, target string, line int) {
	if w.mode == csFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitValueFlow(source, target, line)
}

// recordCSCallResult records a direct C# call-result binding.
func (w *csFlowWalker) recordCSCallResult(node *sitter.Node, target string, line int) {
	if w.mode != csFlowBase || w.facts == nil || node == nil || target == "" {
		return
	}
	call := node
	if call.Type() != "invocation_expression" {
		return
	}
	callee := csCallTarget(call, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}
	calleeID := basetypes.ToNodeIDWithContext(calleeNode, w.em.Context)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: callee.Name}}}}
	if args := call.ChildByFieldName("arguments"); args != nil {
		for i := 0; i < int(args.NamedChildCount()); i++ {
			for _, source := range w.flowSources(csArgumentExpression(args.NamedChild(i))) {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: source, Position: i, Meta: map[string]any{basetypes.MetaArgIndex: i}})
			}
		}
	}
	w.facts.AddCall(fact)
}

type csCallTargetInfo struct {
	Name string
	ID   string
}

func csCallTarget(node *sitter.Node, src []byte) csCallTargetInfo {
	function := node.ChildByFieldName("function")
	if function == nil {
		return csCallTargetInfo{}
	}
	switch function.Type() {
	case "identifier":
		return csCallTargetInfo{Name: strings.TrimSpace(function.Content(src))}
	case "member_access_expression":
		nameNode := function.ChildByFieldName("name")
		if nameNode != nil {
			return csCallTargetInfo{Name: strings.TrimSpace(nameNode.Content(src))}
		}
	}
	if n := function.NamedChildCount(); n > 0 {
		return csCallTargetInfo{Name: strings.TrimSpace(function.NamedChild(int(n) - 1).Content(src))}
	}
	return csCallTargetInfo{Name: strings.TrimSpace(function.Content(src))}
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
		return name
	case "member_access_expression":
		_, receiverType := w.resolveFieldAccess(node)
		return receiverType
	case "invocation_expression":
		return w.inferReturnType(node)
	case "object_creation_expression":
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			return normalizeCSharpTypeName(typeNode.Content(w.src))
		}
	case "cast_expression", "as_expression":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Type() == "type" {
				return normalizeCSharpTypeName(child.Content(w.src))
			}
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
	if function == nil || function.Type() != "member_access_expression" {
		recv := w.ownerReceiver
		if recv != "" {
			if m := methods[recv+"::"+callee.Name]; m.returnType != "" {
				return m.returnType
			}
		}
		return ""
	}
	receiverNode := function.ChildByFieldName("expression")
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
	node := &basetypes.Node{
		ID:        paramID,
		Kind:      basetypes.KindParam,
		Name:      name,
		FilePath:  w.filePath,
		StartLine: line,
		StartCol:  col,
		EndLine:   line,
		EndCol:    col + len(name),
		Language:  basetypes.LanguageCSharp,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: paramID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *csFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := csLocalNodeID(name, line, w.filePath, w.em.Context)
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	node := &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindLocal,
		Name:      name,
		FilePath:  w.filePath,
		StartLine: line,
		StartCol:  col,
		EndLine:   line,
		EndCol:    col + len(name),
		Language:  basetypes.LanguageCSharp,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	return id
}

func (w *csFlowWalker) emitValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func csLocalNodeID(name string, line int, filePath string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: filePath, IsResolved: false}, pc)
}

func (w *csFlowWalker) handleReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" {
		return
	}
	if node.Type() != "invocation_expression" {
		return
	}
	callee := csCallTarget(node, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: localID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeReturnsTo, Line: line})
	edge.Meta = map[string]any{basetypes.MetaCalleeTarget: callee.Name}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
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
