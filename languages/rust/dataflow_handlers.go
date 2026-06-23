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
	localID := w.ensureRsLocalNode(name, line)
	for _, srcID := range w.exprSources(valueNode) {
		w.emitRsValueFlow(srcID, localID, line)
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
			localID = w.ensureRsLocalNode(name, line)
		}
		for _, srcID := range w.exprSources(right) {
			w.emitRsValueFlow(srcID, localID, line)
		}
		w.handleRsReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "field_expression" {
		w.handleRsFieldWrite(left)
	}
}

func (w *rsFlowWalker) handleRsCall(node *sitter.Node) {
	if node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeTo := string(basetypes.MakeToNodeCALL(callee).ToNodeID())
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
			w.result.Edges = append(w.result.Edges, &basetypes.Edge{
				From: basetypes.NodeString(srcID),
				To:   basetypes.NodeString(calleeTo),
				Kind: basetypes.EdgeArgOf, SourceFile: w.filePath, Line: line,
				Meta: map[string]any{basetypes.MetaArgIndex: i},
			})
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
		w.result.Edges = append(w.result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(srcID),
			To:   basetypes.NodeString(w.ownerID),
			Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		})
	}
}

func (w *rsFlowWalker) handleRsFieldWrite(node *sitter.Node) {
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
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(w.ownerID),
		To:   basetypes.MakeToNodeUNRESOLVED(receiver + "." + field).ToNodeID(),
		Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line,
	})
}
