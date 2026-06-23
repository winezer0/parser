package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *tsFlowWalker) handleVariableDeclaration(node *sitter.Node) {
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
			name := strings.TrimSpace(nameNode.Content(w.src))
			if name == "" {
				continue
			}
			line := int(nameNode.StartPoint().Row) + 1
			localID := w.ensureLocalNode(name, line)
			for _, srcID := range w.exprSources(valueNode) {
				w.emitValueFlow(srcID, localID, line)
			}
			w.emitReturnsToExpr(valueNode, localID, line)
			w.scope.bindings[name] = []string{localID}
			if typeName := tsVariableTypeName(child, w.src); typeName != "" {
				w.scope.types[name] = typeName
			} else if receiverType := w.resolveExprType(valueNode); receiverType != "" {
				w.scope.types[name] = receiverType
			}
			continue
		}
		w.bindPatternValue(nameNode, valueNode, tsVariableTypeName(child, w.src))
	}
}

func (w *tsFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line)
		for _, srcID := range w.exprSources(right) {
			w.emitValueFlow(srcID, localID, line)
		}
		w.emitReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		if receiverType := w.resolveExprType(right); receiverType != "" {
			w.scope.types[name] = receiverType
		}
		return
	}
	if tsIsPatternNode(left) {
		w.bindPatternValue(left, right, "")
		return
	}
	if tsIsMemberLikeAccess(left) {
		w.handleMemberWrite(left)
	}
}

func (w *tsFlowWalker) handleAugmentedAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	line := int(left.StartPoint().Row) + 1
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line)
		for _, srcID := range append(w.exprSources(left), w.exprSources(right)...) {
			w.emitValueFlow(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
	if tsIsMemberLikeAccess(left) {
		w.emitMemberRead(left)
		w.emitMemberWrite(left)
		return
	}
}

func (w *tsFlowWalker) handleCall(node *sitter.Node) {
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := tsCallTarget(functionNode, w.src)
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
			edge := basetypes.MakeEdge(basetypes.NodeString(srcID), callee, basetypes.EdgeArgOf, w.filePath, line)
			edge.Meta = map[string]any{basetypes.MetaArgIndex: i}
			w.result.Edges = append(w.result.Edges, edge)
		}
	}
}

func (w *tsFlowWalker) handleMemberRead(node *sitter.Node) {
	if !tsIsReadableMemberAccess(node) {
		return
	}
	w.emitMemberRead(node)
}

func (w *tsFlowWalker) bindPatternValue(patternNode, valueNode *sitter.Node, declaredType string) {
	if patternNode == nil {
		return
	}
	line := int(patternNode.StartPoint().Row) + 1
	sources := w.exprSources(valueNode)
	returnsTarget := tsUnderlyingCallExpression(valueNode)
	w.bindPatternSources(patternNode, sources, declaredType, line)
	if returnsTarget != nil {
		w.emitReturnsToPattern(patternNode, returnsTarget, line)
	}
}

func (w *tsFlowWalker) bindPatternSources(patternNode *sitter.Node, sourceIDs []string, declaredType string, line int) {
	if patternNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := strings.TrimSpace(patternNode.Content(w.src))
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line)
		for _, srcID := range sourceIDs {
			w.emitValueFlow(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		if declaredType != "" {
			w.scope.types[name] = declaredType
		}
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.bindPatternSources(patternNode.NamedChild(i), sourceIDs, declaredType, line)
		}
	case "pair_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("value"), sourceIDs, declaredType, line)
	case "object_assignment_pattern", "assignment_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("left"), sourceIDs, declaredType, line)
	}
}

func (w *tsFlowWalker) emitReturnsToPattern(patternNode, callNode *sitter.Node, line int) {
	if patternNode == nil || callNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := strings.TrimSpace(patternNode.Content(w.src))
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line)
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

func (w *tsFlowWalker) handleMemberWrite(node *sitter.Node) {
	if !tsIsWritableMemberAccess(node) {
		return
	}
	w.emitMemberWrite(node)
}

func (w *tsFlowWalker) handleUpdateExpression(node *sitter.Node) {
	if node == nil || node.Type() != "update_expression" {
		return
	}
	argument := node.ChildByFieldName("argument")
	if !tsIsMemberLikeAccess(argument) {
		return
	}
	w.emitMemberRead(argument)
	w.emitMemberWrite(argument)
}

func (w *tsFlowWalker) emitMemberRead(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	edge := basetypes.MakeEdge(
		basetypes.NodeString(w.ownerID),
		basetypes.ToNode{ID: field.id, IsResolved: true},
		basetypes.EdgeReads,
		w.filePath,
		line,
	)
	edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	if field.isStatic {
		edge.Meta[basetypes.MetaIsStaticAccess] = true
	}
	w.result.Edges = append(w.result.Edges, edge)
}

// handleReturnStatement 处理 return 语句，发射 returns_to 边
func (w *tsFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil {
		return
	}
	call := tsUnderlyingCallExpression(expr)
	line := int(node.StartPoint().Row) + 1
	if call != nil {
		// return someCall() → returns_to 边指向被调用函数
		functionNode := call.ChildByFieldName("function")
		if functionNode != nil {
			callee := tsCallTarget(functionNode, w.src)
			if callee.Name != "" {
				edge := basetypes.MakeEdge(basetypes.NodeString(w.ownerID), callee, basetypes.EdgeReturnsTo, w.filePath, line)
				edge.Meta = map[string]any{basetypes.MetaCalleeTarget: callee.Name}
				w.result.Edges = append(w.result.Edges, edge)
			}
		}
		return
	}
	// return expr → value_flow 边从表达式源指向 owner
	for _, srcID := range w.exprSources(expr) {
		edge := basetypes.MakeEdge(basetypes.NodeString(srcID), basetypes.ToNode{ID: basetypes.NodeString(w.ownerID), IsResolved: true}, basetypes.EdgeReturnsTo, w.filePath, line)
		w.result.Edges = append(w.result.Edges, edge)
	}
}

func (w *tsFlowWalker) emitMemberWrite(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	edge := basetypes.MakeEdge(
		basetypes.NodeString(w.ownerID),
		basetypes.ToNode{ID: field.id, IsResolved: true},
		basetypes.EdgeWrites,
		w.filePath,
		line,
	)
	edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	if field.isStatic {
		edge.Meta[basetypes.MetaIsStaticAccess] = true
	}
	w.result.Edges = append(w.result.Edges, edge)
}
