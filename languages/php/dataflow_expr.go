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
		text := strings.TrimSpace(node.Content(w.src))
		name := strings.TrimPrefix(text, "$")
		return append([]string(nil), w.scope.bindings[name]...)
	case basetypes.MetaName:
		return w.exprSourcesNamed(node)
	case "member_access_expression", "nullsafe_member_access_expression":
		return nil
	case "function_call_expression":
		callee := w.phpCallTargetName(node)
		if callee != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.ContextSnapshot())}
		}
	case "member_call_expression":
		callee := w.phpCallTargetName(node)
		if callee != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.ContextSnapshot())}
		}
	case "scoped_call_expression":
		callee := w.phpCallTargetName(node)
		if callee != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.ContextSnapshot())}
		}
	case "object_creation_expression":
		name := w.extractNewClassName(node)
		if name != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, TypeName: name, IsResolved: false}, w.em.ContextSnapshot())}
		}
	case "integer", "float":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguagePHP, IsResolved: false}, w.em.ContextSnapshot())}
	case "string":
		text := node.Content(w.src)
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: text, Language: basetypes.LanguagePHP, IsResolved: false}, w.em.ContextSnapshot())}
	case "boolean":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguagePHP, IsResolved: false}, w.em.ContextSnapshot())}
	case "null":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "null", Language: basetypes.LanguagePHP, IsResolved: false}, w.em.ContextSnapshot())}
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
		if con := node.ChildByFieldName("consequence"); con != nil {
			sources = append(sources, w.exprSources(con)...)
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
	if w.mode == phpFlowFull && w.isSimpleFlowRoot(node) {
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
func (w *phpFlowWalker) recordPhpCallResult(node *sitter.Node, target string, line int) {
	if w.mode != phpFlowBase || w.facts == nil || node == nil || target == "" {
		return
	}
	callee := w.phpCallTargetName(node)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	calleeID := basetypes.ToNodeIDWithContext(calleeNode, w.em.ContextSnapshot())
	w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: callee}}}})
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
	text := strings.TrimSpace(node.Content(w.src))
	if ids, ok := w.scope.bindings[text]; ok {
		return append([]string(nil), ids...)
	}
	return nil
}

func (w *phpFlowWalker) phpCallTargetName(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "function_call_expression":
		fn := node.ChildByFieldName("function")
		if fn != nil {
			return strings.TrimSpace(fn.Content(w.src))
		}
	case "member_call_expression":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			return strings.TrimSpace(nameNode.Content(w.src))
		}
	case "scoped_call_expression":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			return strings.TrimSpace(nameNode.Content(w.src))
		}
	}
	return ""
}

func (w *phpFlowWalker) extractNewClassName(node *sitter.Node) string {
	if node == nil || node.Type() != "object_creation_expression" {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		t := c.Type()
		if t == "name" || t == "qualified_name" {
			text := c.Content(w.src)
			if idx := strings.LastIndex(text, "\\"); idx >= 0 {
				return text[idx+1:]
			}
			return text
		}
	}
	return ""
}

func (w *phpFlowWalker) phpUnaryArg(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	op := node.ChildByFieldName("operator")
	arg := node.ChildByFieldName("argument")
	if op != nil && arg != nil {
		return arg
	}
	if arg != nil {
		return arg
	}
	if node.NamedChildCount() > 0 {
		return node.NamedChild(0)
	}
	return nil
}

func (w *phpFlowWalker) ensurePhpLocalNode(name string, line int) string {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, IsResolved: false}, w.em.ContextSnapshot())
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{
		ID: id, Kind: basetypes.KindLocal, Name: name, FilePath: w.filePath,
		StartLine: line, EndLine: line, Language: basetypes.LanguagePHP,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeMemberOf,
		SourceFile: w.filePath, Line: line,
	}))
	return id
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

func (w *phpFlowWalker) handlePhpReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" {
		return
	}
	callee := w.phpCallTargetName(node)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: basetypes.ToNodeIDWithContext(calleeNode, w.em.ContextSnapshot()), To: basetypes.ToNodeFromID(localID),
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		Meta: map[string]any{basetypes.MetaCalleeTarget: callee},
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
