package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *jsFlowWalker) handleVariableDeclaration(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "variable_declarator" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		valueNode := child.ChildByFieldName("value")
		if nameNode.Type() == "identifier" {
			name := nameNode.Content(w.src)
			if name == "" {
				continue
			}
			line := int(nameNode.StartPoint().Row) + 1
			localID := w.ensureLocalNode(name, line, int(nameNode.StartPoint().Column))
			if !w.returnsOnly {
				for _, srcID := range w.exprSources(valueNode) {
					w.emitValueFlow(srcID, localID, line)
				}
			}
			w.emitReturnsToExpr(valueNode, localID, line)
			w.scope.bindings[name] = []string{localID}
			if !w.returnsOnly {
				if typeName := w.constructorTypeName(valueNode); typeName != "" {
					w.scope.types[name] = typeName
					w.emitLocalTypedAs(localID, typeName, line)
				}
			}
			continue
		}
		w.bindPatternValue(nameNode, valueNode)
	}
}

func (w *jsFlowWalker) constructorTypeName(node *sitter.Node) string {
	if node == nil || node.Type() != "new_expression" {
		return ""
	}
	constructor := node.ChildByFieldName("constructor")
	if constructor == nil {
		return ""
	}
	return strings.TrimSpace(constructor.Content(w.src))
}

func (w *jsFlowWalker) emitLocalTypedAs(localID, typeName string, line int) {
	if localID == "" || typeName == "" {
		return
	}
	if !w.hasCurrentFileType(typeName) {
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindType,
		Name:     typeName,
		Language: basetypes.LanguageJavaScript,
	}
	edge := basetypes.MakeEdge(localID, toNode, basetypes.EdgeTypedAs, w.filePath, line)
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *jsFlowWalker) hasCurrentFileType(typeName string) bool {
	for _, node := range w.em.Result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == typeName && node.FilePath == w.filePath {
			return true
		}
	}
	return false
}

func (w *jsFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		if name == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureLocalNode(name, line, int(left.StartPoint().Column))
		}
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(right) {
				w.emitValueFlow(srcID, localID, line)
			}
		}
		w.emitReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if jsIsPatternNode(left) {
		w.bindPatternValue(left, right)
		return
	}
	if jsIsMemberLikeAccess(left) {
		w.handleMemberWrite(left)
	}
}

func (w *jsFlowWalker) handleAugmentedAssignment(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	line := int(left.StartPoint().Row) + 1
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		if name == "" {
			return
		}
		var localID string
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureLocalNode(name, line, int(left.StartPoint().Column))
		}
		for _, srcID := range append(w.exprSources(left), w.exprSources(right)...) {
			w.emitValueFlow(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
	if jsIsMemberLikeAccess(left) {
		w.emitMemberRead(left)
		w.emitMemberWrite(left)
	}
}

func (w *jsFlowWalker) handleCall(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := jsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		for _, srcID := range w.exprSources(arg) {
			edge := basetypes.MakeEdge(srcID, callee, basetypes.EdgeArgOf, w.filePath, line)
			edge.Meta = map[string]any{basetypes.MetaArgIndex: i}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	}
}

func (w *jsFlowWalker) handleMemberRead(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	if !jsIsReadableMemberAccess(node) {
		return
	}
	w.emitMemberRead(node)
}

func (w *jsFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	for _, srcID := range w.exprSources(expr) {
		if srcID == "" {
			continue
		}
		edge := &basetypes.Edge{
			From:       srcID,
			To:         w.ownerID,
			Kind:       basetypes.EdgeReturnsTo,
			SourceFile: w.filePath,
			Line:       line,
		}
		w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	}
}

func (w *jsFlowWalker) bindPatternValue(patternNode, valueNode *sitter.Node) {
	if patternNode == nil {
		return
	}
	line := int(patternNode.StartPoint().Row) + 1
	var sources []string
	if !w.returnsOnly {
		sources = w.exprSources(valueNode)
	}
	returnsTarget := jsUnderlyingCallExpression(valueNode)
	w.bindPatternSources(patternNode, sources, line)
	if returnsTarget != nil {
		w.emitReturnsToPattern(patternNode, returnsTarget, line)
	}
}

func (w *jsFlowWalker) bindPatternSources(patternNode *sitter.Node, sourceIDs []string, line int) {
	if patternNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := patternNode.Content(w.src)
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, int(patternNode.StartPoint().Column))
		for _, srcID := range sourceIDs {
			w.emitValueFlow(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.bindPatternSources(patternNode.NamedChild(i), sourceIDs, line)
		}
	case "pair_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("value"), sourceIDs, line)
	case "object_assignment_pattern", "assignment_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("left"), sourceIDs, line)
	}
}

func (w *jsFlowWalker) emitReturnsToPattern(patternNode, callNode *sitter.Node, line int) {
	if patternNode == nil || callNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := patternNode.Content(w.src)
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, int(patternNode.StartPoint().Column))
		w.scope.bindings[name] = []string{localID}
		w.emitReturnsTo(callNode, localID, line)
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.emitReturnsToPattern(patternNode.NamedChild(i), callNode, line)
		}
	case "pair_pattern":
		w.emitReturnsToPattern(patternNode.ChildByFieldName("value"), callNode, line)
	case "object_assignment_pattern", "assignment_pattern":
		w.emitReturnsToPattern(patternNode.ChildByFieldName("left"), callNode, line)
	}
}

func (w *jsFlowWalker) handleMemberWrite(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	if !jsIsWritableMemberAccess(node) {
		return
	}
	w.emitMemberWrite(node)
}

func (w *jsFlowWalker) handleUpdateExpression(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	if node == nil || node.Type() != "update_expression" {
		return
	}
	argument := node.ChildByFieldName("argument")
	if !jsIsMemberLikeAccess(argument) {
		return
	}
	w.emitMemberRead(argument)
	w.emitMemberWrite(argument)
}

func (w *jsFlowWalker) emitMemberRead(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	edge := basetypes.MakeEdge(w.ownerID, toNode, basetypes.EdgeReads, w.filePath, line)
	edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	if field.isStatic {
		edge.Meta[basetypes.MetaIsStaticAccess] = true
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *jsFlowWalker) emitMemberWrite(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	edge := basetypes.MakeEdge(w.ownerID, toNode, basetypes.EdgeWrites, w.filePath, line)
	edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	if field.isStatic {
		edge.Meta[basetypes.MetaIsStaticAccess] = true
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}
