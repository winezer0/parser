package typescript

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *tsFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case "member_expression", "subscript_expression":
		field, _ := w.resolveFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case "parenthesized_expression", "await_expression", "non_null_expression", "yield_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "as_expression", "satisfies_expression", "type_assertion":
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
	case "instantiation_expression":
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			return w.exprSources(functionNode)
		}
	case "spread_element", "template_substitution":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "pair":
		value := node.ChildByFieldName("value")
		if value != nil {
			return w.exprSources(value)
		}
	case "array", "object", "template_string":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "unary_expression":
		if !tsUnaryOperatorAllowsValueFlow(node, w.src) {
			return nil
		}
		argument := node.ChildByFieldName("argument")
		if argument != nil {
			return w.exprSources(argument)
		}
	case "binary_expression":
		if !tsBinaryOperatorAllowsValueFlow(node, w.src) {
			return nil
		}
		var sources []string
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		sources = append(sources, w.exprSources(left)...)
		sources = append(sources, w.exprSources(right)...)
		return dedupeStrings(sources)
	case "ternary_expression":
		var sources []string
		consequence := node.ChildByFieldName("consequence")
		alternative := node.ChildByFieldName("alternative")
		sources = append(sources, w.exprSources(consequence)...)
		sources = append(sources, w.exprSources(alternative)...)
		return dedupeStrings(sources)
	case "call_expression":
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			callee := tsCallTarget(functionNode, w.src)
			if callee.Name != "" {
				return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}, w.em.Context)}
			}
		}
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

// flowSources selects the expression sources permitted by the active flow mode.
func (w *tsFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == tsFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == tsFlowFull && w.isSimpleFlowRoot(node) {
		return nil
	}
	return w.exprSources(node)
}

// simpleExprSources returns bounded TypeScript sources for BaseValueFlow.
func (w *tsFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression":
		return w.exprSources(node)
	case "parenthesized_expression", "await_expression", "non_null_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	}
	return nil
}

// isSimpleFlowRoot reports roots whose direct propagation is owned by BaseValueFlow.
func (w *tsFlowWalker) isSimpleFlowRoot(node *sitter.Node) bool {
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
		return w.isSimpleFlowRoot(node.NamedChild(0))
	default:
		return false
	}
}

func (w *tsFlowWalker) resolveFieldAccess(node *sitter.Node) (tsFieldInfo, string) {
	receiverType, name := w.resolveFieldReference(node)
	if receiverType == "" || name == "" {
		return tsFieldInfo{}, ""
	}
	field := w.fieldIndex[receiverType+"::"+name]
	return field, receiverType
}

func (w *tsFlowWalker) resolveFieldReference(node *sitter.Node) (string, string) {
	if node == nil {
		return "", ""
	}
	switch node.Type() {
	case "member_expression":
		objectNode := node.ChildByFieldName("object")
		propertyNode := node.ChildByFieldName("property")
		if objectNode == nil || propertyNode == nil {
			return "", ""
		}
		receiverType := w.resolveExprType(objectNode)
		if receiverType == "" {
			return "", ""
		}
		name := strings.TrimSpace(propertyNode.Content(w.src))
		if name == "" {
			return "", ""
		}
		return receiverType, name
	case "subscript_expression":
		objectNode := node.ChildByFieldName("object")
		indexNode := node.ChildByFieldName("index")
		if objectNode == nil || indexNode == nil {
			return "", ""
		}
		receiverType := w.resolveExprType(objectNode)
		if receiverType == "" {
			return "", ""
		}
		name := tsStringLiteralFieldName(indexNode, w.src)
		if name == "" {
			return "", ""
		}
		return receiverType, name
	default:
		return "", ""
	}
}

func (w *tsFlowWalker) resolveExprType(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "this":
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
	case "member_expression", "subscript_expression":
		field, _ := w.resolveFieldAccess(node)
		return field.fieldType
	case "new_expression":
		constructor := node.ChildByFieldName("constructor")
		if constructor == nil {
			return ""
		}
		return normalizeTypeName(strings.TrimSpace(constructor.Content(w.src)))
	default:
		return ""
	}
}

func (w *tsFlowWalker) ensureParamNode(paramID, name string, line, col int) {
	for _, node := range w.em.Result.Nodes {
		if node.ID == paramID {
			return
		}
	}
	paramNode := &basetypes.Node{
		ID:        paramID,
		Kind:      basetypes.KindParam,
		Name:      name,
		FilePath:  w.filePath,
		StartLine: line,
		StartCol:  col,
		EndLine:   line,
		EndCol:    col + len(name),
		Language:  basetypes.LanguageTypeScript,
	}
	w.em.Result.AddNode(w.em.PrepareNode(paramNode))
	node := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	toNode := node
	edge := w.em.Edge(tsemitter.EdgeSpec{From: paramID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

// TODO improve column value passing in ensureLocalNode
func (w *tsFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := tsLocalNodeID(name, line, w.filePath, w.em.Context)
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
		Language:  basetypes.LanguageTypeScript,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	return id
}

func (w *tsFlowWalker) emitValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *tsFlowWalker) emitReturnsToExpr(node *sitter.Node, localID string, line int) {
	for _, call := range tsReturnCallExpressions(node) {
		w.emitReturnsTo(call, localID, line)
	}
}

func (w *tsFlowWalker) emitReturnsTo(call *sitter.Node, localID string, line int) {
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := tsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	callTarget := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}
	toNode := basetypes.ToNode{ID: localID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(callTarget, w.em.Context), To: toNode, Kind: basetypes.EdgeReturnsTo, Line: line, Meta: map[string]any{basetypes.MetaCalleeTarget: callee.Name}})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}
