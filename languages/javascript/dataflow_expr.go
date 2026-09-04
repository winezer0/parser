package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *jsFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier":
		name := node.Content(w.src)
		return append([]string(nil), w.scope.bindings[name]...)
	case "member_expression", "subscript_expression":
		field, _ := w.resolveFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case "parenthesized_expression", "await_expression", "yield_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "spread_element":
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
	case "binary_expression":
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
	case "unary_expression":
		argument := node.ChildByFieldName("argument")
		if argument != nil {
			return w.exprSources(argument)
		}
	case "call_expression":
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			callee := jsCallTarget(functionNode, w.src)
			if callee.Name != "" {
				return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}, w.em.Context)}
			}
		}
	case "number":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: node.Content(w.src), Language: basetypes.LanguageJavaScript, IsResolved: false}, w.em.Context)}
	case "string":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: node.Content(w.src), Language: basetypes.LanguageJavaScript, IsResolved: false}, w.em.Context)}
	case "true", "false", "null":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: node.Content(w.src), Language: basetypes.LanguageJavaScript, IsResolved: false}, w.em.Context)}
	case "this":
		if w.ownerReceiver == "" {
			return nil
		}
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindVariable, Name: w.ownerReceiver, Language: basetypes.LanguageJavaScript, IsResolved: false}, w.em.Context)}
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

// flowSources selects the expression sources permitted by the active flow mode.
func (w *jsFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == jsFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == jsFlowFull && w.isSimpleFlowRoot(node) {
		return nil
	}
	return w.exprSources(node)
}

// simpleExprSources returns bounded JavaScript sources for BaseValueFlow.
func (w *jsFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression", "number", "string", "true", "false", "null":
		return w.exprSources(node)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	}
	return nil
}

// isSimpleFlowRoot reports roots whose direct propagation is owned by BaseValueFlow.
func (w *jsFlowWalker) isSimpleFlowRoot(node *sitter.Node) bool {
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
		return w.isSimpleFlowRoot(node.NamedChild(0))
	default:
		return false
	}
}

func (w *jsFlowWalker) resolveFieldAccess(node *sitter.Node) (jsFieldInfo, string) {
	receiverType, name := w.resolveFieldReference(node)
	if receiverType == "" || name == "" {
		return jsFieldInfo{}, ""
	}
	field := w.fieldIndex[receiverType+"::"+name]
	return field, receiverType
}

func (w *jsFlowWalker) resolveFieldReference(node *sitter.Node) (string, string) {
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
		name := propertyNode.Content(w.src)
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
		name := jsStringLiteralFieldName(indexNode, w.src)
		if name == "" {
			return "", ""
		}
		return receiverType, name
	default:
		return "", ""
	}
}

func (w *jsFlowWalker) resolveExprType(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "this":
		return w.ownerReceiver
	case "identifier":
		name := node.Content(w.src)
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
		return constructor.Content(w.src)
	default:
		return ""
	}
}

func jsStringLiteralFieldName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	if len(text) < 2 {
		return ""
	}
	if (text[0] == '"' && text[len(text)-1] == '"') || (text[0] == '\'' && text[len(text)-1] == '\'') {
		return text[1 : len(text)-1]
	}
	return ""
}

func (w *jsFlowWalker) ensureParamNode(paramID, name string, line, col int) {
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
		Language:  basetypes.LanguageJavaScript,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

// TODO Improve the column value passing of ensureLocalNode
func (w *jsFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := jsLocalNodeID(name, line, w.filePath, w.em.Context)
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
		Language:  basetypes.LanguageJavaScript,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	return id
}

func (w *jsFlowWalker) emitValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *jsFlowWalker) emitReturnsToExpr(node *sitter.Node, localID string, line int) {
	for _, call := range jsReturnCallExpressions(node) {
		w.emitReturnsTo(call, localID, line)
	}
}

func (w *jsFlowWalker) emitReturnsTo(call *sitter.Node, localID string, line int) {
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := jsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	callTarget := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}
	toNode := basetypes.ToNode{ID: localID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(callTarget, w.em.Context), To: toNode, Kind: basetypes.EdgeReturnsTo, Line: line, Meta: map[string]any{basetypes.MetaCalleeTarget: callee.Name}})
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}
