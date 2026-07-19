package cpp

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *cppFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		name := node.Content(w.src)
		return append([]string(nil), w.scope.bindings[name]...)
	case "field_expression":
		field, _ := w.resolveFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case "subscript_expression":
		field, _ := w.resolveFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "call_expression":
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			callee := cppCallTarget(functionNode, w.src)
			if callee.Name != "" {
				return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}, w.em.Context)}
			}
		}
	case "binary_expression":
		var sources []string
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		sources = append(sources, w.exprSources(left)...)
		sources = append(sources, w.exprSources(right)...)
		return dedupeStrings(sources)
	case "conditional_expression":
		var sources []string
		consequence := node.ChildByFieldName("consequence")
		alternative := node.ChildByFieldName("alternative")
		sources = append(sources, w.exprSources(consequence)...)
		sources = append(sources, w.exprSources(alternative)...)
		return dedupeStrings(sources)
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

func (w *cppFlowWalker) resolveFieldAccess(node *sitter.Node) (cppFieldInfo, string) {
	if node == nil {
		return cppFieldInfo{}, ""
	}
	var receiverNode *sitter.Node
	var fieldName string
	switch node.Type() {
	case "field_expression":
		receiverNode = cppFieldExpressionReceiverNode(node)
		fieldName = cppFieldExpressionFieldName(node, w.src)
	case "subscript_expression":
		receiverNode = node.ChildByFieldName("argument")
		indexNode := node.ChildByFieldName("index")
		if indexNode == nil {
			return cppFieldInfo{}, ""
		}
		fieldName = cppStringLiteralFieldName(indexNode, w.src)
	}
	if receiverNode == nil || fieldName == "" {
		return cppFieldInfo{}, ""
	}
	receiverType := w.resolveExprType(receiverNode)
	if receiverType == "" {
		return cppFieldInfo{}, ""
	}
	field := w.fieldIndex[receiverType+"::"+fieldName]
	return field, receiverType
}

func (w *cppFlowWalker) resolveExprType(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier":
		name := node.Content(w.src)
		if name == "" {
			return ""
		}
		if typeName := w.scope.types[name]; typeName != "" {
			return typeName
		}
		if w.localTypeEnv != nil {
			if typeName := w.localTypeEnv[name]; typeName != "" {
				return typeName
			}
		}
		return name
	case "field_expression", "subscript_expression":
		field, _ := w.resolveFieldAccess(node)
		return field.fieldType
	case "this":
		return w.ownerReceiver
	default:
		return ""
	}
}

func (w *cppFlowWalker) ensureParamNode(paramID, name string, line, col int) {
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
		Language:  basetypes.LanguageCpp,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))

	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := basetypes.MakeEdge(paramID, toNode, basetypes.EdgeMemberOf, w.filePath, line)
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *cppFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, IsResolved: false}, w.em.Context)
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
		Language:  basetypes.LanguageCpp,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, w.filePath, line)
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	return id
}

func (w *cppFlowWalker) emitValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	edge := basetypes.MakeEdge(fromID, toNode, basetypes.EdgeValueFlow, w.filePath, line)
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *cppFlowWalker) emitReturnsToExpr(node *sitter.Node, localID string, line int) {
	call := cppUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	w.emitReturnsTo(call, localID, line)
}

func (w *cppFlowWalker) emitReturnsTo(call *sitter.Node, localID string, line int) {
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := cppCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}

	callTarget := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}
	toNode := basetypes.ToNode{ID: localID, IsResolved: true}
	edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(callTarget, w.em.Context), toNode, basetypes.EdgeReturnsTo, w.filePath, line)
	edge.Meta = map[string]any{basetypes.MetaCalleeTarget: callee.Name}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func cppStringLiteralFieldName(node *sitter.Node, src []byte) string {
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

func cppUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "call_expression" {
		return node
	}
	if node.Type() == "parenthesized_expression" && node.NamedChildCount() > 0 {
		return cppUnderlyingCallExpression(node.NamedChild(0))
	}
	return nil
}

func cppCallTarget(node *sitter.Node, src []byte) basetypes.ToNode {
	if node == nil {
		return basetypes.ToNode{}
	}
	name := node.Content(src)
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
