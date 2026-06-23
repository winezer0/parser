package cpp

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *cppFlowWalker) handleDeclaration(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "init_declarator" {
			continue
		}
		declarator := child.ChildByFieldName("declarator")
		if declarator == nil {
			continue
		}
		valueNode := child.ChildByFieldName("value")
		if declarator.Type() != "identifier" {
			continue
		}
		name := declarator.Content(w.src)
		if name == "" {
			continue
		}
		line := int(declarator.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line)
		for _, srcID := range w.exprSources(valueNode) {
			w.emitValueFlow(srcID, localID, line)
		}
		w.emitReturnsToExpr(valueNode, localID, line)
		w.scope.bindings[name] = []string{localID}
		if valueNode != nil {
			if receiverType := w.resolveExprType(valueNode); receiverType != "" {
				w.scope.types[name] = receiverType
			}
		}
	}
}

func (w *cppFlowWalker) handleAssignment(node *sitter.Node) {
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
	if left.Type() == "field_expression" {
		w.emitMemberWrite(left)
	}
}

func (w *cppFlowWalker) handleCall(node *sitter.Node) {
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := cppCallTarget(functionNode, w.src)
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

func (w *cppFlowWalker) handleMemberRead(node *sitter.Node) {
	if !cppIsReadableMemberAccess(node) {
		return
	}
	w.emitMemberRead(node)
}

func (w *cppFlowWalker) handleMemberWrite(node *sitter.Node) {
	if !cppIsWritableMemberAccess(node) {
		return
	}
	w.emitMemberWrite(node)
}

func (w *cppFlowWalker) handleReturnStatement(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		value := node.NamedChild(i)
		if value == nil {
			continue
		}
		call := cppUnderlyingCallExpression(value)
		if call == nil {
			continue
		}
		functionNode := call.ChildByFieldName("function")
		if functionNode == nil {
			continue
		}
		callee := cppCallTarget(functionNode, w.src)
		if callee.Name == "" && callee.ID == "" {
			continue
		}
		edge := basetypes.MakeEdge(basetypes.NodeString(w.ownerID), basetypes.ToNode{NodeKind: basetypes.KindVariable, QualName: "return_of", Name: w.ownerID, IsResolved: false}, basetypes.EdgeReturnsTo, w.filePath, int(node.StartPoint().Row)+1)
		edge.Meta = map[string]any{basetypes.MetaCalleeTarget: callee.Name}
		w.result.Edges = append(w.result.Edges, edge)
	}
}

func (w *cppFlowWalker) handleUpdateExpression(node *sitter.Node) {
	if node == nil || node.Type() != "update_expression" {
		return
	}
	argument := node.ChildByFieldName("argument")
	if argument == nil {
		return
	}
	if argument.Type() == "field_expression" {
		w.emitMemberRead(argument)
		w.emitMemberWrite(argument)
	} else if argument.Type() == "identifier" {
		name := argument.Content(w.src)
		line := int(argument.StartPoint().Row) + 1
		for _, srcID := range w.exprSources(argument) {
			localID := w.ensureLocalNode(name, line)
			w.emitValueFlow(srcID, localID, line)
		}
	}
}

func (w *cppFlowWalker) emitMemberRead(node *sitter.Node) {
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
	w.result.Edges = append(w.result.Edges, edge)
}

func (w *cppFlowWalker) emitMemberWrite(node *sitter.Node) {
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
	w.result.Edges = append(w.result.Edges, edge)
}
