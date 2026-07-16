package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *pyFlowWalker) handleAssignment(node *sitter.Node) {
	if node.Type() != "assignment" {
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
			localID = w.ensureLocalNode(name, line, int(left.StartPoint().Column))
		}
		for _, srcID := range w.exprSources(right) {
			w.emitValueFlow(srcID, localID, line)
		}
		w.handleReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "attribute" {
		objNode := left.ChildByFieldName("object")
		attrNode := left.ChildByFieldName("attribute")
		if objNode != nil && attrNode != nil {
			objText := strings.TrimSpace(objNode.Content(w.src))
			attrText := strings.TrimSpace(attrNode.Content(w.src))
			if objText != "" && attrText != "" {
				line := int(left.StartPoint().Row) + 1
				edge := &basetypes.Edge{
					From: w.ownerID,
					To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: attrText, TypeName: objText, IsResolved: false}.ToNodeID(),
					Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line,
				}
				w.em.AddEdgeObj(edge)
				for _, srcID := range w.exprSources(right) {
					w.emitValueFlow(srcID, basetypes.ToNode{NodeKind: basetypes.KindField, Name: attrText, TypeName: objText, IsResolved: false}.ToNodeID(), line)
				}
			}
		}
	}
}

func (w *pyFlowWalker) handleCall(node *sitter.Node) {
	if node.Type() != "call" {
		return
	}
	fn := node.ChildByFieldName("function")
	if fn == nil {
		return
	}
	callee := w.pyCallExprTarget(node)
	if callee == "" {
		return
	}
	calleeTo := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}.ToNodeID()
	argList := node.ChildByFieldName("arguments")
	if argList == nil {
		return
	}
	// 语义分类
	cs := classifyPythonCall(fn, w.src)
	queryKey := cs.queryKey
	if cs.category != "" && queryKey == "" && argList.NamedChildCount() > 0 {
		if first := argList.NamedChild(0); first != nil {
			txt := strings.Trim(first.Content(w.src), `'"`)
			if txt != "" && first.Type() == "string" {
				queryKey = txt
			}
		}
	}
	line := int(node.StartPoint().Row) + 1
	for i := 0; i < int(argList.NamedChildCount()); i++ {
		arg := argList.NamedChild(i)
		if arg == nil {
			continue
		}
		for _, srcID := range w.exprSources(arg) {
			meta := map[string]any{basetypes.MetaArgIndex: i}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
				if queryKey != "" {
					meta[basetypes.MetaQueryKey] = queryKey
				}
			}
			edge := &basetypes.Edge{
				From: srcID,
				To:   calleeTo,
				Kind: basetypes.EdgeArgOf, SourceFile: w.filePath, Line: line,
				Meta: meta,
			}
			w.em.AddEdgeObj(edge)
		}
	}
}

func (w *pyFlowWalker) handleReturn(node *sitter.Node) {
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
			From: srcID,
			To:   w.ownerID,
			Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		}
		w.em.AddEdgeObj(edge)
	}
}

func (w *pyFlowWalker) pyFieldPath(node *sitter.Node) string {
	if node == nil || node.Type() != "attribute" {
		return ""
	}
	obj := node.ChildByFieldName("object")
	attr := node.ChildByFieldName("attribute")
	if obj == nil || attr == nil {
		return ""
	}
	objText := strings.TrimSpace(obj.Content(w.src))
	attrText := strings.TrimSpace(attr.Content(w.src))
	if objText == "" || attrText == "" {
		return ""
	}
	return objText + "." + attrText
}
