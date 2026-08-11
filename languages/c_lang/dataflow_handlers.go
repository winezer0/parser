package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *cFlowWalker) handleCDeclaration(node *sitter.Node) {
	if node.Type() != "declaration" {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() != "init_declarator" {
			continue
		}
		name := cExtractDeclaratorName(child, w.src)
		if name == "" {
			continue
		}
		valueNode := child.ChildByFieldName("value")
		if valueNode == nil {
			w.scope.bindings[name] = nil
			continue
		}
		line := int(child.StartPoint().Row) + 1
		localID := w.ensureCLocalNode(name, line, int(child.StartPoint().Column))
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(valueNode) {
				w.emitCValueFlow(srcID, localID, line)
			}
		}
		w.handleCReturnsToExpr(valueNode, localID, line)
		w.scope.bindings[name] = []string{localID}
	}
}

func (w *cFlowWalker) handleCAssignment(node *sitter.Node) {
	if node.Type() != "assignment_expression" {
		return
	}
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
			localID = w.ensureCLocalNode(name, line, int(left.StartPoint().Column))
		}
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(right) {
				w.emitCValueFlow(srcID, localID, line)
			}
		}
		w.handleCReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "field_expression" {
		if w.returnsOnly {
			return
		}
		line := int(left.StartPoint().Row) + 1
		receiverNode := left.ChildByFieldName("argument")
		fieldNode := left.ChildByFieldName("field")
		if receiverNode == nil || fieldNode == nil {
			return
		}
		receiver := strings.TrimSpace(receiverNode.Content(w.src))
		field := strings.TrimSpace(fieldNode.Content(w.src))
		if receiver != "" && field != "" {
			edge := &basetypes.Edge{
				From: w.ownerID,
				To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: field, TypeName: receiver, IsResolved: false}, w.em.Context),
				Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line,
			}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	}
}

func (w *cFlowWalker) handleCCall(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	if node.Type() != "call_expression" {
		return
	}
	callee := cCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeTo := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.Context)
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
			edge := &basetypes.Edge{
				From: srcID,
				To:   calleeTo,
				Kind: basetypes.EdgeArgOf, SourceFile: w.filePath, Line: line,
				Meta: map[string]any{basetypes.MetaArgIndex: i},
			}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	}
}

func (w *cFlowWalker) handleCReturn(node *sitter.Node) {
	if node.Type() != "return_statement" {
		return
	}
	var expr *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil {
			expr = c
			break
		}
	}
	if expr == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	for _, srcID := range w.exprSources(expr) {
		if srcID == "" {
			continue
		}
		edge := &basetypes.Edge{
			From: srcID, To: w.ownerID,
			Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		}
		w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	}
}
