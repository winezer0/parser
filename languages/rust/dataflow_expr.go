package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *rsFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case operationCallableKind1, callsyntax.RustAsyncBlock:
		return nil
	case "identifier":
		return append(w.exprSourcesIdentifier(node), w.rsMutableContentRead(node)...)
	case operationSyntaxFieldExpression, operationSyntaxIndexExpression:
		if access, ok := w.memberLocation(node); ok {
			return []string{w.locationValues().Read(access)}
		}
		return nil
	case "call_expression":
		return w.exprSourcesCall(node)
	case "scoped_identifier":
		return nil
	case "scoped_type_identifier":
		return nil
	case "integer_literal", "float_literal":
		return w.rsLiteralSources(node)
	case "string_literal":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: node.Content(w.src), Language: basetypes.LanguageRust, IsResolved: false})}
	case "boolean_literal":
		return w.rsLiteralSources(node)
	case "char_literal":
		return w.rsLiteralSources(node)
	case "parenthesized_expression":
		return w.exprSourcesFirstChild(node)
	case "binary_expression":
		return w.exprSourcesBinary(node)
	case "unary_expression":
		return w.exprSourcesFirstChild(node)
	case "if_expression":
		return w.exprSourcesIf(node)
	case "match_expression":
		return w.exprSourcesMatch(node)
	case "block":
		return append([]string(nil), w.blockTailSources[node.StartByte()]...)
	case "tuple_expression", "array_expression":
		return w.exprSourcesChildren(node)
	case "struct_expression":
		return w.exprSourcesStruct(node)
	case "await_expression":
		if child := rustAwaitedAsyncBlock(node); child != nil {
			return append([]string(nil), w.asyncResults[child.StartByte()]...)
		}
		return w.exprSourcesFirstChild(node)
	case "try_expression":
		return w.exprSourcesFirstChild(node)
	case "reference_expression":
		return w.exprSourcesFirstChild(node)
	case "deref_expression":
		return w.exprSourcesFirstChild(node)
	}
	return w.exprSourcesChildren(node)
}

// simpleExprSources returns bounded Rust sources supported by BaseValueFlow.
func (w *rsFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "await_expression":
		if child := rustAwaitedAsyncBlock(node); child != nil {
			return append([]string(nil), w.asyncResults[child.StartByte()]...)
		}
		return nil
	case "identifier", "scoped_identifier", "scoped_type_identifier", "integer_literal", "float_literal", "string_literal", "boolean_literal", "char_literal":
		return w.exprSources(node)
	case "parenthesized_expression":
		return w.exprSourcesFirstChild(node)
	case "call_expression":
		// A call result is represented by returns_to, never by its argument sources.
		return nil
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *rsFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == rsFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == rsFlowFull && w.facts != nil && w.facts.Collected && w.isSimpleFlowRoot(node) {
		return w.rsMutableContentRead(node)
	}
	return w.exprSources(node)
}

// emitRsAssignment records or emits a direct Rust assignment.
func (w *rsFlowWalker) emitRsAssignment(source, target string, node *sitter.Node) {
	if node == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == rsFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line, SourceCol: col})
		}
		return
	}
	w.emitRsValueFlow(source, target, line, col)
}

// isRsBaseSource reports whether an expression is supported by BaseValueFlow.
func (w *rsFlowWalker) isRsBaseSource(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "scoped_identifier", "scoped_type_identifier", "integer_literal", "float_literal", "string_literal", "boolean_literal", "char_literal":
		return true
	case "parenthesized_expression":
		return node.NamedChildCount() > 0 && w.isRsBaseSource(node.NamedChild(0))
	default:
		return false
	}
}

// recordRsCallResult records Rust's callee-to-local call-result relationship.
func (w *rsFlowWalker) recordRsCallResult(node *sitter.Node, target string, line int) {
	if node == nil || target == "" {
		return
	}
	call := rsUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	w.refineRsCallReceiver(call)
	callee := rsCallTargetName(call, w.src)
	if callee == "" {
		return
	}
	calleeNode := w.flowCallTarget(call)
	calleeID := w.em.ToNodeID(calleeNode)
	line = rustPosition(call).Line
	receiver := rustCallFunction(call)
	var receiverValues []string
	if receiver != nil {
		receiverValues = w.exprSources(receiver.ChildByFieldName(operationValueField))
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, CallCol: rustPosition(call).Column, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: calleeID, basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaReturnsToCall: true, basetypes.MetaCallReceiverValues: receiverValues}}}}
	fact.ResultFacts[0].Meta[basetypes.MetaCallResultAwaited] = callsyntax.CallResultAwaited(call)
	fact.ResultFacts[0].Meta[basetypes.MetaCallResultSucceeded] = rustCallResultSucceeded(call)
	fact.BaseComplete = !w.callHasUncertainStorage(call)
	if w.mode == rsFlowBase && w.facts != nil {
		w.facts.AddCall(fact)
	} else if w.facts == nil || !w.facts.Collected {
		materializeRsCallFact(fact, w.em)
	}
}

// rustCallResultSucceeded records only the actual try projection without crossing another computation.
func rustCallResultSucceeded(call *sitter.Node) bool {
	for parent := call.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "try_expression":
			return true
		case "await_expression", "parenthesized_expression":
			continue
		default:
			return false
		}
	}
	return false
}

// isSimpleFlowRoot reports roots whose direct propagation is owned by BaseValueFlow.
func (w *rsFlowWalker) isSimpleFlowRoot(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "scoped_identifier", "scoped_type_identifier", "integer_literal", "float_literal", "string_literal", "boolean_literal", "char_literal":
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

// exprSourcesIdentifier Returns identifier binding sources
func (w *rsFlowWalker) exprSourcesIdentifier(node *sitter.Node) []string {
	key := w.bindingKey(node, false)
	if key == "" {
		return nil
	}
	if sources := w.scope.bindings[key]; len(sources) > 0 {
		return append([]string(nil), sources...)
	}
	if w.em != nil && w.em.Result.LexicalIndex != nil {
		lookup := w.expressions.lookup(node.Content(w.src), "", node)
		if lookup.State != basetypes.LexicalBound {
			return nil
		}
		if id := w.expressions.graphDeclaration(lookup.Binding); id != "" {
			return []string{id}
		}
	}
	return nil
}

// exprSourcesCall Returns function source nodes for call expressions
func (w *rsFlowWalker) exprSourcesCall(node *sitter.Node) []string {
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return nil
	}
	return []string{w.em.ToNodeID(w.flowCallTarget(node))}
}

// rsUnderlyingCallExpression returns the call that provides the value of a
// wrapped expression such as source().field or source()?.field.
func rsUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "call_expression":
		return node
	case "parenthesized_expression", "field_expression", "index_expression", "try_expression", "await_expression", "reference_expression", "deref_expression":
		for _, field := range []string{"value", "index", "argument"} {
			if child := node.ChildByFieldName(field); child != nil {
				if call := rsUnderlyingCallExpression(child); call != nil {
					return call
				}
			}
		}
		if node.NamedChildCount() > 0 {
			return rsUnderlyingCallExpression(node.NamedChild(0))
		}
	}
	return nil
}

// returnSources preserves the callable target for return source().field and
// other expressions whose value is produced by a nested call.
func (w *rsFlowWalker) returnSources(node *sitter.Node) []string {
	call := rsUnderlyingCallExpression(node)
	if call == nil {
		return w.flowSources(node)
	}
	callee := rsCallTargetName(call, w.src)
	if callee == "" {
		return w.flowSources(node)
	}
	return []string{

		w.em.ToNodeID(basetypes.ToNode{
			NodeKind: basetypes.KindFunction, Name: callee, Language: basetypes.LanguageRust, IsResolved: false,
		}),
	}
}

// rsLiteralSources Returns Rust literal source nodes
func (w *rsFlowWalker) rsLiteralSources(node *sitter.Node) []string {
	return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageRust, IsResolved: false})}
}

// exprSourcesFirstChild Returns the source of the first named child
func (w *rsFlowWalker) exprSourcesFirstChild(node *sitter.Node) []string {
	if node.NamedChildCount() > 0 {
		return w.exprSources(node.NamedChild(0))
	}
	return nil
}

// exprSourcesBinary Merges left and right sources of a binary expression
func (w *rsFlowWalker) exprSourcesBinary(node *sitter.Node) []string {
	var sources []string
	sources = append(sources, w.exprSources(node.ChildByFieldName("left"))...)
	sources = append(sources, w.exprSources(node.ChildByFieldName("right"))...)
	return dedupeRsStrings(sources)
}

// exprSourcesIf Merges branch sources of an if expression
func (w *rsFlowWalker) exprSourcesIf(node *sitter.Node) []string {
	var sources []string
	if con := node.ChildByFieldName("consequence"); con != nil {
		sources = append(sources, w.exprSourcesBranch(con)...)
	}
	if alt := node.ChildByFieldName("alternative"); alt != nil {
		sources = append(sources, w.exprSourcesBranch(alt)...)
	}
	return dedupeRsStrings(sources)
}

// exprSourcesBranch resolves a branch body before its later walk has populated tail caches.
func (w *rsFlowWalker) exprSourcesBranch(node *sitter.Node) []string {
	if node != nil && node.Type() == "block" {
		if tail := rustTailExpression(node, w.src); tail != nil {
			return w.exprSources(tail)
		}
	}
	return w.exprSources(node)
}

// exprSourcesMatch Merges match arm value sources
func (w *rsFlowWalker) exprSourcesMatch(node *sitter.Node) []string {
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "match_arm" {
			if value := child.ChildByFieldName("value"); value != nil {
				sources = append(sources, w.exprSourcesBranch(value)...)
			}
		}
		if child.Type() == "match_block" {
			for armIndex := 0; armIndex < int(child.NamedChildCount()); armIndex++ {
				arm := child.NamedChild(armIndex)
				if arm != nil && arm.Type() == "match_arm" {
					if value := arm.ChildByFieldName("value"); value != nil {
						sources = append(sources, w.exprSourcesBranch(value)...)
					}
				}
			}
		}
	}
	return dedupeRsStrings(sources)
}

// exprSourcesStruct Merges struct field initializer sources
func (w *rsFlowWalker) exprSourcesStruct(node *sitter.Node) []string {
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		switch c.Type() {
		case "field_initializer_list", "base_field_initializer":
			sources = append(sources, w.exprSourcesChildren(c)...)
		case "shorthand_field_initializer":
			sources = append(sources, w.exprSourcesChildren(c)...)
		}
	}
	return dedupeRsStrings(sources)
}

// exprSourcesChildren Merges all named child sources
func (w *rsFlowWalker) exprSourcesChildren(node *sitter.Node) []string {
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeRsStrings(sources)
}

func rsCallTargetName(node *sitter.Node, src []byte) string {
	fn := rustCallFunction(node)
	if fn == nil {
		return ""
	}
	switch fn.Type() {
	case "identifier":
		return strings.TrimSpace(fn.Content(src))
	case "field_expression":
		fieldNode := fn.ChildByFieldName("field")
		if fieldNode != nil {
			return strings.TrimSpace(fieldNode.Content(src))
		}
		return strings.TrimSpace(fn.Content(src))
	case "scoped_identifier":
		nameNode := fn.ChildByFieldName("name")
		if nameNode != nil {
			return strings.TrimSpace(nameNode.Content(src))
		}
		return strings.TrimSpace(fn.Content(src))
	default:
		return strings.TrimSpace(fn.Content(src))
	}
}
