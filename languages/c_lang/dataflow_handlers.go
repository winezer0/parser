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
		w.bindLocationObject(localID, declarator, valueNode)
		line := int(declarator.StartPoint().Row) + 1
		sources := w.flowSources(valueNode)
		if valueNode.Type() == operationSyntaxCallExpression {
			sources = nil
		}
		for _, srcID := range sources {
			w.emitCAssignment(srcID, localID, declarator, sitter.ContainsNamedType(valueNode, "subscript_expression"))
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
	if access, ok := w.memberLocation(left); ok {
		w.writeLocationValue(access, right)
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
		w.bindLocationObject(localID, binding.declarator, right)
		sources := w.flowSources(right)
		if right.Type() == operationSyntaxCallExpression {
			sources = nil
		}
		for _, srcID := range sources {
			w.emitCAssignment(srcID, localID, left, sitter.ContainsNamedType(right, "subscript_expression"))
		}
		if w.mode == cFlowBase {
			w.recordCCallResult(right, localID, line)
		}
		return
	}
	// Field writes are owned by StructuralFacts in both flow modes.
}

// handleCCall preserves the selected callee and exact callsite for each argument.
func (w *cFlowWalker) handleCCall(node *sitter.Node) {
	if node.Type() != "call_expression" {
		return
	}
	callee := cCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeNode, selected := cCallBinding(w.em.Result, node, callee)
	calleeID := w.em.ToNodeID(calleeNode)
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	at := cPosition(node)
	callArity := cCallArgCount(node)
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		for _, source := range w.flowSources(arg) {
			meta := cFlowCallMeta(selected, w.ownerID, calleeID)
			if sitter.ContainsNamedType(arg, "subscript_expression") {
				meta[basetypes.MetaCandidate] = true
			}
			meta[basetypes.MetaArgIndex] = basetypes.ParameterIndexFromZeroBased(i)
			if w.mode == cFlowBase && w.facts != nil {
				w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, ArgCount: callArity, CallLine: at.Line, CallCol: at.Column, BaseComplete: true, ArgumentFacts: []basetypes.CallArgumentFact{{Source: source, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: meta}}})
			} else {
				w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: source, To: calleeNode, Kind: basetypes.EdgeArgOf, SourceFile: w.filePath, Line: at.Line, SourceCol: at.Column, ArgCount: callArity, Meta: meta}))
			}
		}
	}
	w.recordCCallEffects(node, calleeNode)
}

// cFlowCallMeta retains lexical authority and the exact caller across materialization.
func cFlowCallMeta(selected map[string]any, owner, callee string) map[string]any {
	meta := make(map[string]any, len(selected)+2)
	for key, value := range selected {
		meta[key] = value
	}
	meta[basetypes.MetaCallerCallable], meta[basetypes.MetaCalleeTarget] = owner, callee
	return meta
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
	if expr.Type() == "call_expression" {
		w.recordCCallResult(expr, w.ownerID, cPosition(expr).Line)
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column)
	sources := w.flowSources(expr)
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		if w.mode == cFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind, Meta: cIndexedCandidateMeta(sitter.ContainsNamedType(expr, "subscript_expression"))})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: w.em.Result.EndpointIdentity(w.ownerID),
			Kind: kind, SourceFile: w.filePath, Line: line, SourceCol: col, Meta: cIndexedCandidateMeta(sitter.ContainsNamedType(expr, "subscript_expression")),
		}))
	}
}
