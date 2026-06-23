package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *phpFlowWalker) handlePhpAssignment(node *sitter.Node) {
	if node.Type() != "assignment_expression" {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if left.Type() == "variable_name" || left.Type() == "variable" {
		text := strings.TrimSpace(left.Content(w.src))
		name := strings.TrimPrefix(text, "$")
		if name == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensurePhpLocalNode(name, line)
		}
		for _, srcID := range w.exprSources(right) {
			w.emitPhpValueFlow(srcID, localID, line)
		}
		w.handlePhpReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "member_access_expression" || left.Type() == "nullsafe_member_access_expression" {
		fieldPath := w.phpFieldPath(left)
		if fieldPath != "" {
			line := int(left.StartPoint().Row) + 1
			w.result.Edges = append(w.result.Edges, &basetypes.Edge{
				From: basetypes.NodeString(w.ownerID),
				To:   basetypes.MakeToNodeUNRESOLVED(fieldPath).ToNodeID(),
				Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line,
			})
		}
	}
}

func (w *phpFlowWalker) handlePhpCall(node *sitter.Node) {
	callee := w.phpCallTargetName(node)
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

func (w *phpFlowWalker) handlePhpReturn(node *sitter.Node) {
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
		w.result.Edges = append(w.result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(srcID),
			To:   basetypes.NodeString(w.ownerID),
			Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		})
	}
}

func (w *phpFlowWalker) phpFieldPath(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	obj := node.ChildByFieldName("object")
	nameNode := node.ChildByFieldName("name")
	if obj == nil || nameNode == nil {
		return ""
	}
	objText := strings.TrimSpace(obj.Content(w.src))
	nameText := strings.TrimSpace(nameNode.Content(w.src))
	if objText == "" || nameText == "" {
		return ""
	}
	return objText + "." + nameText
}
