package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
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
			localID = w.ensurePhpLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		sources := w.flowSources(right)
		for _, srcID := range sources {
			w.emitPhpAssignment(srcID, localID, line)
		}
		if w.mode == phpFlowBase {
			w.recordPhpCallResult(right, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "member_access_expression" || left.Type() == "nullsafe_member_access_expression" {
		if w.mode != phpFlowFull {
			return
		}
		fieldPath := w.phpFieldPath(left)
		if fieldPath != "" {
			line := int(left.StartPoint().Row) + 1
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: w.ownerID,
				To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldPath, Language: basetypes.LanguagePHP, IsResolved: false},
				Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line,
			}))
		}
	}
}

func (w *phpFlowWalker) handlePhpCall(node *sitter.Node) {
	callee := w.phpCallTargetName(node)
	if callee == "" {
		return
	}
	calleeTo := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false})
	if w.mode == phpFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeTo, int(node.StartPoint().Row)+1) {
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
			if w.mode == phpFlowBase {
				if w.facts != nil {
					w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, BaseComplete: true, ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}}}})
				}
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: calleeNode, Kind: basetypes.EdgeArgOf,
				SourceFile: w.filePath, Line: line, Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)},
			}))
		}
		if w.mode == phpFlowBase && len(sources) == 0 && !w.isPhpBaseSource(arg) && w.facts != nil {
			w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, BaseComplete: false})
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
	sources := w.flowSources(expr)
	if w.mode == phpFlowBase && len(sources) == 0 {
		switch expr.Type() {
		case "function_call_expression", "member_call_expression", "scoped_call_expression":
			if callee := w.phpCallTargetName(expr); callee != "" {
				sources = []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false})}
			}
		}
	}
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		switch expr.Type() {
		case "function_call_expression", "member_call_expression", "scoped_call_expression":
			kind = basetypes.EdgeReturnsTo
		}
		if w.mode == phpFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: kind})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: basetypes.ToNodeFromID(w.ownerID), Kind: kind,
			SourceFile: w.filePath, Line: line,
		}))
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
