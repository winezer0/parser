package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *rsFlowWalker) handleRsLetDecl(node *sitter.Node) {
	if node.Type() != "let_declaration" {
		return
	}
	pattern := node.ChildByFieldName("pattern")
	if pattern == nil || pattern.Type() != "identifier" {
		return
	}
	name := strings.TrimSpace(pattern.Content(w.src))
	if name == "" || name == "_" {
		return
	}
	line := int(pattern.StartPoint().Row) + 1
	valueNode := node.ChildByFieldName("value")
	if valueNode == nil {
		w.scope.bindings[name] = nil
		return
	}
	localID := w.ensureRsLocalNode(name, line, int(pattern.StartPoint().Column))
	if !w.returnsOnly {
		for _, srcID := range w.exprSources(valueNode) {
			w.emitRsValueFlow(srcID, localID, line)
		}
	}
	w.handleRsReturnsToExpr(valueNode, localID, line)
	w.scope.bindings[name] = []string{localID}
}

func (w *rsFlowWalker) handleRsAssignment(node *sitter.Node) {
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
		if name == "" || name == "_" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureRsLocalNode(name, line, int(left.StartPoint().Column))
		}
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(right) {
				w.emitRsValueFlow(srcID, localID, line)
			}
		}
		w.handleRsReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "field_expression" {
		if w.returnsOnly {
			return
		}
		w.handleRsFieldWrite(left)
	}
}

func (w *rsFlowWalker) handleRsCall(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	if node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	// Semantic classification
	fn := node.ChildByFieldName("function")
	cs := classifyRustCall(fn, w.src)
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
			meta := map[string]any{basetypes.MetaArgIndex: i}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			edge := &basetypes.Edge{
				From: srcID,
				To:   calleeTo,
				Kind: basetypes.EdgeArgOf, SourceFile: w.filePath, Line: line,
				Meta: meta,
			}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	}
}

func (w *rsFlowWalker) handleRsReturn(node *sitter.Node) {
	if node.Type() != "return_expression" {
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
			From: w.ownerID, To: srcID, Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		}
		w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	}
}

func (w *rsFlowWalker) handleRsFieldWrite(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
	if node == nil || node.Type() != "field_expression" {
		return
	}
	receiverNode := node.ChildByFieldName("value")
	fieldNode := node.ChildByFieldName("field")
	if receiverNode == nil || fieldNode == nil {
		return
	}
	receiver := strings.TrimSpace(receiverNode.Content(w.src))
	field := strings.TrimSpace(fieldNode.Content(w.src))
	if receiver == "" || field == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	edge := &basetypes.Edge{
		From: w.ownerID,
		To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: field, TypeName: receiver, IsResolved: false}, w.em.Context),
		Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line,
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}
