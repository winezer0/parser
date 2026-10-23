package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *phpFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "variable_name":
		return w.selectedSources(node)
	case basetypes.MetaName:
		return w.exprSourcesNamed(node)
	case "member_access_expression", "nullsafe_member_access_expression":
		return nil
	case "function_call_expression", "member_call_expression", "scoped_call_expression":
		if callee, ok := w.phpCallTargetNode(node); ok {
			return []string{w.em.ToNodeID(callee)}
		}
	case "object_creation_expression":
		name := extractPHPNewClassName(node, w.src)
		if name != "" {
			return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, TypeName: name, IsResolved: false})}
		}
	case "integer", "float":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguagePHP, IsResolved: false})}
	case "string":
		text := node.Content(w.src)
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: text, Language: basetypes.LanguagePHP, IsResolved: false})}
	case "boolean":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguagePHP, IsResolved: false})}
	case "null":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "null", Language: basetypes.LanguagePHP, IsResolved: false})}
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "binary_expression":
		var sources []string
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		sources = append(sources, w.exprSources(left)...)
		sources = append(sources, w.exprSources(right)...)
		return dedupePhpStrings(sources)
	case "unary_op_expression":
		arg := w.phpUnaryArg(node)
		if arg != nil {
			return w.exprSources(arg)
		}
	case "conditional_expression":
		var sources []string
		if body := node.ChildByFieldName("body"); body != nil {
			sources = append(sources, w.exprSources(body)...)
		} else if condition := node.ChildByFieldName("condition"); condition != nil {
			sources = append(sources, w.exprSources(condition)...)
		}
		if alt := node.ChildByFieldName("alternative"); alt != nil {
			sources = append(sources, w.exprSources(alt)...)
		}
		return dedupePhpStrings(sources)
	case "array_creation_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupePhpStrings(sources)
	case "array_element_expression":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	case "subscript_expression":
		val := node.ChildByFieldName("left")
		if val != nil {
			return w.exprSources(val)
		}
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupePhpStrings(sources)
}

// simpleExprSources returns bounded PHP sources supported by BaseValueFlow.
func (w *phpFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "variable_name", "integer", "float", "string", "boolean", "null":
		return w.exprSources(node)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	case "arguments", "argument", "named_argument":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.simpleExprSources(node.NamedChild(i))...)
		}
		return dedupePhpStrings(sources)
	case "binary_expression":
		if !strings.Contains(node.Content(w.src), "??") {
			return nil
		}
		var sources []string
		sources = append(sources, w.simpleExprSources(node.ChildByFieldName("left"))...)
		sources = append(sources, w.simpleExprSources(node.ChildByFieldName("right"))...)
		return dedupePhpStrings(sources)
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *phpFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == phpFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == phpFlowFull && w.facts != nil && w.facts.Collected && w.isSimpleFlowRoot(node) {
		return nil
	}
	return w.exprSources(node)
}

// emitPhpAssignment records or emits a direct PHP assignment.
func (w *phpFlowWalker) emitPhpAssignment(source, target string, line int) {
	if w.mode == phpFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitPhpValueFlow(source, target, line)
}

// isPhpBaseSource reports whether an expression is supported by BaseValueFlow.
func (w *phpFlowWalker) isPhpBaseSource(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "argument", "named_argument":
		return node.NamedChildCount() == 1 && w.isPhpBaseSource(node.NamedChild(0))
	case "variable_name", "integer", "float", "string", "boolean", "null":
		return true
	case "parenthesized_expression":
		return node.NamedChildCount() > 0 && w.isPhpBaseSource(node.NamedChild(0))
	case "binary_expression":
		return strings.Contains(node.Content(w.src), "??")
	default:
		return false
	}
}

// recordPhpCallResult records PHP's callee-to-local call-result relationship.
func (w *phpFlowWalker) recordPhpCallResult(node *sitter.Node, target string) {
	node = phpUnderlyingCall(node)
	if w.mode != phpFlowBase || w.facts == nil || node == nil || target == "" {
		return
	}
	calleeNode, ok := w.phpCallTargetNode(node)
	if !ok {
		return
	}
	calleeID := w.em.ToNodeID(calleeNode)
	callLine := int(node.StartPoint().Row) + 1
	callCol := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: callLine, CallCol: callCol, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: calleeID, basetypes.MetaReturnsToCall: true, basetypes.MetaCallerCallable: w.ownerID}}}})
}

// isSimpleFlowRoot reports roots whose direct propagation is owned by BaseValueFlow.
func (w *phpFlowWalker) isSimpleFlowRoot(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "variable_name", "name", "integer", "float", "string", "boolean", "null":
		return true
	case "parenthesized_expression":
		if node.NamedChildCount() == 0 {
			return false
		}
		return w.isSimpleFlowRoot(node.NamedChild(0))
	default:
		return false
	}
}

func (w *phpFlowWalker) exprSourcesNamed(node *sitter.Node) []string {
	lookup := w.expressions.lookup(node.Content(w.src), basetypes.LexicalNamespaceConstant, node)
	if lookup.State == basetypes.LexicalBound {
		if id := w.expressions.graphDeclaration(lookup.Binding); id != "" {
			return []string{id}
		}
	}
	return nil
}

// phpCallTargetNode uses the same AST-site receiver evidence as structural calls.
func (w *phpFlowWalker) phpCallTargetNode(node *sitter.Node) (basetypes.ToNode, bool) {
	if node == nil {
		return basetypes.ToNode{}, false
	}
	switch node.Type() {
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression", "object_creation_expression":
		target, _ := w.expressions.callTarget(phpCallFromNode(node, w.src))
		return target, true
	}
	return basetypes.ToNode{}, false
}

func (w *phpFlowWalker) phpUnaryArg(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	return node.ChildByFieldName("argument")
}

func (w *phpFlowWalker) emitPhpValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: basetypes.ToNodeFromID(toID), Kind: basetypes.EdgeValueFlow,
		SourceFile: w.filePath, Line: line,
	}))
}

func (w *phpFlowWalker) handlePhpReturnsToExpr(node *sitter.Node, localID string) {
	node = phpUnderlyingCall(node)
	if node == nil || localID == "" {
		return
	}
	calleeNode, ok := w.phpCallTargetNode(node)
	if !ok {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: w.em.ToNodeID(calleeNode), To: basetypes.ToNodeFromID(localID),
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath,
		Line: int(node.StartPoint().Row) + 1, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		Meta: map[string]any{basetypes.MetaCalleeTarget: w.em.ToNodeID(calleeNode), basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaReturnsToCall: true},
	}))
}

func dedupePhpStrings(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, s := range list {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
