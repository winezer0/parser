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
		if child == nil || child.Type() != "init_declarator" {
			continue
		}
		declarator := child.ChildByFieldName("declarator")
		valueNode := child.ChildByFieldName("value")
		if declarator == nil || valueNode == nil {
			continue
		}
		ids := w.scope.bindings[declarator.StartByte()]
		if len(ids) == 0 {
			continue
		}
		localID := ids[0]
		line := int(declarator.StartPoint().Row) + 1
		sources := w.flowSources(valueNode)
		for _, srcID := range sources {
			w.emitCAssignment(srcID, localID, line)
		}
		if w.mode == cFlowBase {
			w.recordCCallResult(valueNode, localID, line)
		}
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
		binding := w.tenv.resolve(w.ownerID, name, left)
		if binding == nil {
			return
		}
		ids := w.scope.bindings[binding.key]
		if len(ids) == 0 {
			return
		}
		localID := ids[0]
		sources := w.flowSources(right)
		for _, srcID := range sources {
			w.emitCAssignment(srcID, localID, line)
		}
		if w.mode == cFlowBase {
			w.recordCCallResult(right, localID, line)
		}
		return
	}
	// Field writes are owned by StructuralFacts in both flow modes.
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
