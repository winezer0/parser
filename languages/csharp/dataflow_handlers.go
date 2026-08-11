package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *csFlowWalker) handleLocalDecl(node *sitter.Node) {
	if node.Type() != "local_declaration_statement" {
		return
	}
	var decl *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "variable_declaration" {
			decl = child
			break
		}
	}
	if decl == nil {
		return
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		declarator := decl.NamedChild(i)
		if declarator == nil || declarator.Type() != "variable_declarator" {
			continue
		}
		nameNode := declarator.ChildByFieldName("name")
		if nameNode == nil && declarator.NamedChildCount() > 0 {
			nameNode = declarator.NamedChild(0)
		}
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(w.src))
		if name == "" {
			continue
		}
		valueNode := declarator.ChildByFieldName("value")
		if valueNode == nil && declarator.NamedChildCount() > 1 {
			valueNode = declarator.NamedChild(1)
		}
		if valueNode == nil {
			w.scope.bindings[name] = nil
			if typeNode := decl.ChildByFieldName("type"); typeNode != nil {
				w.scope.types[name] = normalizeCSharpTypeName(typeNode.Content(w.src))
			}
			continue
		}
		line := int(nameNode.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line, int(nameNode.StartPoint().Column))
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(valueNode) {
				w.emitValueFlow(srcID, localID, line)
			}
		}
		w.handleReturnsToExpr(valueNode, localID, line)
		w.scope.bindings[name] = []string{localID}
		if typeNode := decl.ChildByFieldName("type"); typeNode != nil {
			w.scope.types[name] = normalizeCSharpTypeName(typeNode.Content(w.src))
		} else if receiverType := w.resolveExprType(valueNode); receiverType != "" {
			w.scope.types[name] = receiverType
		}
	}
}

func (w *csFlowWalker) handleAssignment(node *sitter.Node) {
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
		w.handleReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		if receiverType := w.resolveExprType(right); receiverType != "" {
			w.scope.types[name] = receiverType
		}
		return
	}
	if left.Type() == "member_access_expression" {
		if w.returnsOnly {
			return
		}
		fieldID, _ := w.resolveFieldAccess(left)
		if fieldID != "" {
			line := int(left.StartPoint().Row) + 1
			for _, srcID := range w.exprSources(right) {
				w.emitValueFlow(srcID, fieldID, line)
			}
		}
	}
}

func (w *csFlowWalker) handleCall(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := csCallTarget(node, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	// semantic classification
	cs := classifyCSharpCall(functionNode, w.src)
	var calleeToNode basetypes.ToNode
	if callee.ID != "" {
		calleeToNode = basetypes.ToNode{ID: callee.ID, IsResolved: true}
	} else {
		calleeToNode = basetypes.ToNode{ID: basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}, w.em.Context), IsResolved: true}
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
			meta := map[string]any{basetypes.MetaArgIndex: i}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			edge := basetypes.MakeEdge(srcID, calleeToNode, basetypes.EdgeArgOf, w.filePath, line)
			edge.Meta = meta
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	}
}

func (w *csFlowWalker) handleReturn(node *sitter.Node) {
	if node.Type() != "return_statement" {
		return
	}
	var expr *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() != "semicolon" {
			expr = child
			break
		}
	}
	if expr == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	ownerNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	for _, srcID := range w.exprSources(expr) {
		if srcID == "" {
			continue
		}
		w.em.Result.AddEdge(w.em.PrepareEdge(basetypes.MakeEdge(srcID, ownerNode, basetypes.EdgeReturnsTo, w.filePath, line)))
	}
}

func (w *csFlowWalker) handleMemberRead(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	if !csIsReadableContext(node, w.src) {
		return
	}
	fieldID, receiverType := w.resolveFieldAccess(node)
	if fieldID == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: fieldID, IsResolved: true}
	edge := basetypes.MakeEdge(w.ownerID, toNode, basetypes.EdgeReads, w.filePath, line)
	edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
	if f, ok := w.fieldIndex[receiverType+"::"+extractMemberName(node, w.src)]; ok && f.isStatic {
		edge.Meta[basetypes.MetaIsStaticAccess] = true
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func extractMemberName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "member_access_expression" {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return strings.TrimSpace(nameNode.Content(src))
}

func csIsReadableContext(node *sitter.Node, src []byte) bool {
	if node == nil || node.Type() != "member_access_expression" {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return true
	}
	if parent.Type() == "invocation_expression" {
		if fn := parent.ChildByFieldName("function"); fn != nil && fn.Equal(node) {
			return false
		}
	}
	if parent.Type() == "assignment_expression" {
		if left := parent.ChildByFieldName("left"); left != nil && left.Equal(node) {
			return false
		}
	}
	if parent.Type() == "postfix_unary_expression" || parent.Type() == "prefix_unary_expression" {
		text := strings.TrimSpace(parent.Content(src))
		if strings.HasPrefix(text, "++") || strings.HasPrefix(text, "--") || strings.HasSuffix(text, "++") || strings.HasSuffix(text, "--") {
			return false
		}
	}
	return true
}
