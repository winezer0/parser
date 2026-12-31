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
	case phpFlowAnonymousCallable, phpFlowArrowCallable:
		return nil
	case "variable_name":
		return append(w.selectedSources(node), w.phpOpaqueContentReads(node)...)
	case basetypes.MetaName:
		return w.exprSourcesNamed(node)
	case "member_access_expression", "nullsafe_member_access_expression":
		if access, ok := w.memberLocation(node); ok {
			return []string{w.locationValues().Read(access)}
		}
		return nil
	case "function_call_expression", "member_call_expression", "scoped_call_expression":
		if callee, ok := w.phpCallTargetNode(node); ok {
			return append([]string{w.em.ToNodeID(callee)}, w.phpCapturedOutputRead(node)...)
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
	case operationSyntaxSubscriptExpression:
		if access, ok := w.memberLocation(node); ok {
			return []string{w.locationValues().Read(access)}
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
	if node != nil && node.Type() == "argument" && node.NamedChildCount() == 1 {
		child := node.NamedChild(0)
		if child != nil && (child.Type() == phpFlowAnonymousCallable || child.Type() == phpFlowArrowCallable) {
			return w.phpCallableSource(child)
		}
	}
	if node != nil && (node.Type() == phpFlowAnonymousCallable || node.Type() == phpFlowArrowCallable) {
		return w.phpCallableSource(node)
	}
	if w.mode == phpFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == phpFlowFull && w.facts != nil && w.facts.Collected && w.isSimpleFlowRoot(node) {
		return dedupePhpStrings(append(w.phpDynamicSimpleSources(node), w.phpOpaqueContentReads(node)...))
	}
	return w.exprSources(node)
}

// phpNestedCallableSources retains callable values stored in literal arguments without reading their bodies.
func (w *phpFlowWalker) phpNestedCallableSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case phpFlowAnonymousCallable, phpFlowArrowCallable:
		return w.phpCallableSource(node)
	case "argument", "named_argument", "parenthesized_expression", "array_creation_expression", "array_element_initializer":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.phpNestedCallableSources(node.NamedChild(i))...)
		}
		return sources
	}
	return nil
}

// phpCallableSource selects the existing lexical declaration for this exact syntax site.
func (w *phpFlowWalker) phpCallableSource(node *sitter.Node) []string {
	for id, closure := range w.closureBodies {
		if closure != nil && closure.StartByte() == node.StartByte() && closure.EndByte() == node.EndByte() {
			return []string{id}
		}
	}
	return nil
}

const (
	phpFlowAnonymousCallable = "anonymous_function"
	phpFlowArrowCallable     = "arrow_function"
)

// emitPhpAssignment records or emits a direct PHP assignment.
func (w *phpFlowWalker) emitPhpAssignment(source, target string, node *sitter.Node) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == phpFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col})
		}
		return
	}
	w.emitPhpValueFlow(source, target, line, col)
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
	if w.mode != phpFlowBase || w.facts == nil || node == nil || target == "" || w.phpCurlContentMode(node) == basetypes.CallContentModeOutput {
		return
	}
	calleeNode, ok := w.phpCallTargetNode(node)
	if !ok {
		return
	}
	calleeID := w.em.ToNodeID(calleeNode)
	callLine := int(node.StartPoint().Row) + 1
	callCol := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: callLine, CallCol: callCol, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: calleeID, basetypes.MetaReturnsToCall: true, basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaCallReceiverValues: w.exprSources(node.ChildByFieldName(sourceAccessObject))}}}})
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

func (w *phpFlowWalker) emitPhpValueFlow(fromID, toID string, line, col int) {
	if fromID == "" || toID == "" {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: w.em.Result.EndpointIdentity(toID), Kind: basetypes.EdgeValueFlow,
		SourceFile: w.filePath, Line: line, SourceCol: col,
	}))
}

func (w *phpFlowWalker) handlePhpReturnsToExpr(node *sitter.Node, localID string) {
	node = phpUnderlyingCall(node)
	if node == nil || localID == "" || w.phpCurlContentMode(node) == basetypes.CallContentModeOutput {
		return
	}
	calleeNode, ok := w.phpCallTargetNode(node)
	if !ok {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: w.em.ToNodeID(calleeNode), To: w.em.Result.EndpointIdentity(localID),
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath,
		Line: int(node.StartPoint().Row) + 1, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		Meta: map[string]any{basetypes.MetaCalleeTarget: w.em.ToNodeID(calleeNode), basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaReturnsToCall: true, basetypes.MetaCallReceiverValues: w.exprSources(node.ChildByFieldName(sourceAccessObject))},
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

// handlePhpReturn locates the returned expression before collecting or emitting its flow.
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
	w.handlePhpReturnExpression(expr)
}

// handlePhpReturnExpression shares explicit and arrow expression return semantics.
func (w *phpFlowWalker) handlePhpReturnExpression(expr *sitter.Node) {
	if expr == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column)
	if call := phpUnderlyingCall(expr); call != nil {
		curlMode := w.phpCurlContentMode(call)
		if curlMode == "" {
			w.bindPhpCapturedOutput(call, w.ownerID)
		}
		if curlMode == basetypes.CallContentModeOutput {
			return
		}
		if w.mode == phpFlowBase {
			w.recordPhpCallResult(call, w.ownerID)
		} else {
			w.handlePhpReturnsToExpr(call, w.ownerID)
		}
		return
	}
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
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: kind,
			SourceFile: w.filePath, Line: line, SourceCol: col,
		}))
	}
}

// phpFieldPath resolves the receiver/member path of a flow expression.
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
