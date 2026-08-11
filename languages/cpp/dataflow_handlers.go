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
		localID := w.ensureLocalNode(name, line, int(declarator.StartPoint().Column))
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(valueNode) {
				w.emitValueFlow(srcID, localID, line)
			}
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
		localID := w.ensureLocalNode(name, line, int(left.StartPoint().Column))
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(right) {
				w.emitValueFlow(srcID, localID, line)
			}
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
	if w.returnsOnly {
		return
	}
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
			edge := basetypes.MakeEdge(srcID, callee, basetypes.EdgeArgOf, w.filePath, line)
			edge.Meta = map[string]any{basetypes.MetaArgIndex: i}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	}
}

func (w *cppFlowWalker) handleMemberRead(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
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
		line := int(node.StartPoint().Row) + 1
		for _, srcID := range w.exprSources(value) {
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
}

func (w *cppFlowWalker) handleUpdateExpression(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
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
			localID := w.ensureLocalNode(name, line, int(argument.StartPoint().Column))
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
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	edge := basetypes.MakeEdge(w.ownerID, toNode, basetypes.EdgeReads, w.filePath, line)
	edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *cppFlowWalker) emitMemberWrite(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	edge := basetypes.MakeEdge(w.ownerID, toNode, basetypes.EdgeWrites, w.filePath, line)
	edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}
