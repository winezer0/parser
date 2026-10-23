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
		key := w.bindingKey(left, true)
		if key == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[key]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			lookup := w.bindingAt(left, true)
			localID = w.expressions.graphDeclaration(lookup.Binding)
			if localID == "" {
				return
			}
		}
		sources := w.flowSources(right)
		for _, srcID := range sources {
			w.emitPhpAssignment(srcID, localID, line)
		}
		if w.mode == phpFlowBase {
			w.recordPhpCallResult(right, localID)
		} else if callee, ok := w.phpCallTargetNode(right); ok {
			calleeID := w.em.ToNodeID(callee)
			if w.facts == nil || !w.facts.HasBaseCompleteCall(w.ownerID, calleeID, line) {
				w.handlePhpReturnsToExpr(right, localID)
			}
		}
		w.scope.bindings[key] = []string{localID}
		return
	}
	if left.Type() == "member_access_expression" || left.Type() == "nullsafe_member_access_expression" {
		if w.mode != phpFlowFull {
			return
		}
		fieldPath := w.phpFieldPath(left)
		if fieldPath != "" {
			line := int(left.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column)
			site := phpFieldWriteSite{ownerID: w.ownerID, line: line, col: col}
			if _, exists := w.fieldWriteSites[site]; exists {
				return
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: w.ownerID,
				To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldPath, Language: basetypes.LanguagePHP, IsResolved: false},
				Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line, SourceCol: col,
			}))
			if w.fieldWriteSites == nil {
				w.fieldWriteSites = make(map[phpFieldWriteSite]struct{})
			}
			w.fieldWriteSites[site] = struct{}{}
		}
	}
}

func (w *phpFlowWalker) handlePhpCall(node *sitter.Node) {
	calleeNode, ok := w.phpCallTargetNode(node)
	if !ok {
		return
	}
	calleeTo := w.em.ToNodeID(calleeNode)
	line := int(node.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == phpFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeTo, line) {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		sources := w.flowSources(arg)
		for _, srcID := range sources {
			if w.mode == phpFlowBase {
				if w.facts != nil {
					w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: true, ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}}}})
				}
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: calleeNode, Kind: basetypes.EdgeArgOf,
				SourceFile: w.filePath, Line: line, SourceCol: col, Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i), basetypes.MetaCallerCallable: w.ownerID},
			}))
		}
		if w.mode == phpFlowBase && len(sources) == 0 && !w.isPhpBaseSource(arg) && w.facts != nil {
			w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: false})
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
	if call := phpUnderlyingCall(expr); call != nil {
		if w.mode == phpFlowBase {
			w.recordPhpCallResult(call, w.ownerID)
		} else {
			w.handlePhpReturnsToExpr(call, w.ownerID)
		}
		return
	}
	line := int(node.StartPoint().Row) + 1
	sources := w.flowSources(expr)
	if w.mode == phpFlowBase && len(sources) == 0 {
		switch expr.Type() {
		case "function_call_expression", "member_call_expression", "scoped_call_expression":
			if callee, ok := w.phpCallTargetNode(expr); ok {
				sources = []string{w.em.ToNodeID(callee)}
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
