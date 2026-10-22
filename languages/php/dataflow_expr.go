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
	case "function_call_expression", "member_call_expression", "scoped_call_expression":
		if callee, ok := w.phpCallTargetNode(node); ok {
			return []string{w.em.ToNodeID(callee)}
		}
	case "object_creation_expression":
		name := w.extractNewClassName(node)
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
	w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: callLine, CallCol: callCol, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: w.phpCallTargetName(node)}}}})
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

// phpCallTargetNode uses the same AST-site receiver evidence as structural calls.
func (w *phpFlowWalker) phpCallTargetNode(node *sitter.Node) (basetypes.ToNode, bool) {
	name := w.phpCallTargetName(node)
	if name == "" || node == nil {
		return basetypes.ToNode{}, false
	}
	args := phpCountArguments(node.ChildByFieldName("arguments"))
	target := basetypes.ToNode{Language: basetypes.LanguagePHP, IsResolved: false, ArgCount: args}
	switch node.Type() {
	case "function_call_expression":
		target.NodeKind, target.Name = basetypes.KindFunction, name
		if call := phpCaptureFunctionCall(node, w.src); call.isDynamic {
			target.Name = call.dynamicKey
			if target.Name == "" {
				target.Name = "*"
			}
		}
	case "member_call_expression":
		if nameNode := node.ChildByFieldName("name"); nameNode != nil && nameNode.Type() == "variable_name" {
			call := phpCaptureDynamicMemberCall(node, w.src)
			key := call.dynamicKey
			if key == "" {
				key = "*"
			}
			target.NodeKind, target.Name, target.Method, target.TypeName = basetypes.KindMethod, key, key, "*"
			break
		}
		call := phpCaptureMemberCall(node, w.src)
		target.NodeKind, target.Method = basetypes.KindMethod, name
		target.TypeName = phpCallReceiverTarget(phpResolveCallReceiverType(call, w.typeEnv, w.src))
	case "scoped_call_expression":
		call := phpCaptureScopedCall(node, w.src)
		target.NodeKind, target.Method, target.TypeName = basetypes.KindMethod, name, phpScopedReceiverType(node, call.receiver, w.src, w.em.Result.ImportBindingFacts)
	default:
		return basetypes.ToNode{}, false
	}
	return target, true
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
	return node.ChildByFieldName("argument")
}

func (w *phpFlowWalker) ensurePhpLocalNode(name string, line, col int) string {
	id := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: w.filePath, IsResolved: false})
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name), Language: basetypes.LanguagePHP,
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

func (w *phpFlowWalker) handlePhpReturnsToExpr(node *sitter.Node, localID string) {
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
		Meta: map[string]any{basetypes.MetaCalleeTarget: w.phpCallTargetName(node)},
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
