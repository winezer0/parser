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
		if !w.returnsOnly {
			for _, srcID := range w.exprSources(right) {
				w.emitValueFlow(srcID, localID, line)
			}
		}
		w.handleReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "attribute" {
		if w.returnsOnly {
			return
		}
		objNode := left.ChildByFieldName("object")
		attrNode := left.ChildByFieldName("attribute")
		if objNode != nil && attrNode != nil {
			objText := strings.TrimSpace(objNode.Content(w.src))
			attrText := strings.TrimSpace(attrNode.Content(w.src))
			if objText != "" && attrText != "" {
				line := int(left.StartPoint().Row) + 1
				// EdgeWrites is now emitted by emitPythonWrites in reads.go.
				// Dataflow only tracks value flow here.
				for _, srcID := range w.exprSources(right) {
					w.emitValueFlow(srcID, basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: attrText, TypeName: objText, IsResolved: false}, w.em.Context), line)
				}
			}
		}
	}
}

func (w *pyFlowWalker) handleCall(node *sitter.Node) {
	if w.returnsOnly {
		return
	}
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
	calleeTo := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.Context)
	argList := node.ChildByFieldName("arguments")
	if argList == nil {
		return
	}
	// Semantic classification.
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
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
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
		w.em.Result.AddEdge(w.em.PrepareEdge(edge))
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
