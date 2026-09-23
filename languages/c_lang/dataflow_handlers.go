package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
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
		localID := w.ensureCLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column))
		sources := w.flowSources(valueNode)
		for _, srcID := range sources {
			w.emitCAssignment(srcID, localID, line)
		}
		if w.mode == cFlowBase {
			w.recordCCallResult(valueNode, localID, line)
		}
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
			localID = w.ensureCLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		sources := w.flowSources(right)
		for _, srcID := range sources {
			w.emitCAssignment(srcID, localID, line)
		}
		if w.mode == cFlowBase {
			w.recordCCallResult(right, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "field_expression" {
		line := int(left.StartPoint().Row) + 1
		receiverNode := left.ChildByFieldName("argument")
		fieldNode := left.ChildByFieldName("field")
		if receiverNode == nil || fieldNode == nil {
			return
		}
		receiver := strings.TrimSpace(receiverNode.Content(w.src))
		field := strings.TrimSpace(fieldNode.Content(w.src))
		if receiver != "" && field != "" {
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: w.ownerID,
				To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: field, TypeName: receiver, IsResolved: false},
				Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line,
			}))
		}
	}
}

func (w *cFlowWalker) handleCCall(node *sitter.Node) {
	if node.Type() != "call_expression" {
		return
	}
	callee := cCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeTo := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false})
	if w.mode == cFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeTo, int(node.StartPoint().Row)+1) {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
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
		sources := w.flowSources(arg)
		for _, srcID := range sources {
			if w.mode == cFlowBase {
				if w.facts != nil {
					w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, BaseComplete: true, ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}}}})
				}
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: calleeNode, Kind: basetypes.EdgeArgOf,
				SourceFile: w.filePath, Line: line,
				Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)},
			}))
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
	sources := w.flowSources(expr)
	if w.mode == cFlowBase && len(sources) == 0 && expr.Type() == "call_expression" {
		if callee := cCallTargetName(expr, w.src); callee != "" {
			sources = []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false})}
		}
	}
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		if expr.Type() == "call_expression" {
			kind = basetypes.EdgeReturnsTo
		}
		if w.mode == cFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: kind})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: basetypes.ToNodeFromID(w.ownerID),
			Kind: kind, SourceFile: w.filePath, Line: line,
		}))
	}
}
