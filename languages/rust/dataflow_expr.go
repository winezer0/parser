package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *rsFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		return w.exprSourcesIdentifier(node)
	case "field_expression":
		return nil
	case "call_expression":
		return w.exprSourcesCall(node)
	case "scoped_identifier":
		return w.exprSourcesScopedIdentifier(node)
	case "scoped_type_identifier":
		return w.exprSourcesNamed(node)
	case "integer_literal", "float_literal":
		return w.rsLiteralSources(node)
	case "string_literal":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: node.Content(w.src), Language: basetypes.LanguageRust, IsResolved: false}, w.em.Context)}
	case "boolean_literal":
		return w.rsLiteralSources(node)
	case "char_literal":
		return w.rsLiteralSources(node)
	case "parenthesized_expression":
		return w.exprSourcesFirstChild(node)
	case "binary_expression":
		return w.exprSourcesBinary(node)
	case "unary_expression":
		return w.exprSourcesField(node, "argument")
	case "if_expression":
		return w.exprSourcesIf(node)
	case "match_expression":
		return w.exprSourcesMatch(node)
	case "block":
		return w.exprSourcesChildren(node)
	case "tuple_expression", "array_expression":
		return w.exprSourcesChildren(node)
	case "struct_expression":
		return w.exprSourcesStruct(node)
	case "await_expression":
		return w.exprSourcesFirstChild(node)
	case "try_expression":
		return w.exprSourcesFirstChild(node)
	case "reference_expression":
		return w.exprSourcesField(node, "value")
	case "deref_expression":
		return w.exprSourcesField(node, "value")
	}
	return w.exprSourcesChildren(node)
}

// simpleExprSources returns bounded Rust sources supported by BaseValueFlow.
func (w *rsFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "scoped_identifier", "scoped_type_identifier", "integer_literal", "float_literal", "string_literal", "boolean_literal", "char_literal":
		return w.exprSources(node)
	case "parenthesized_expression":
		return w.exprSourcesFirstChild(node)
	case "call_expression":
		var sources []string
		args := node.ChildByFieldName("arguments")
		if args == nil {
			return nil
		}
		for i := 0; i < int(args.NamedChildCount()); i++ {
			sources = append(sources, w.simpleExprSources(args.NamedChild(i))...)
		}
		return dedupeRsStrings(sources)
	case "arguments":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.simpleExprSources(node.NamedChild(i))...)
		}
		return dedupeRsStrings(sources)
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *rsFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == rsFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == rsFlowFull && w.isSimpleFlowRoot(node) {
		return nil
	}
	return w.exprSources(node)
}

// emitRsAssignment records or emits a direct Rust assignment.
func (w *rsFlowWalker) emitRsAssignment(source, target string, line int) {
	if w.mode == rsFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitRsValueFlow(source, target, line)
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
	if w.mode != rsFlowBase || w.facts == nil || node == nil || target == "" || node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	calleeID := basetypes.ToNodeIDWithContext(calleeNode, w.em.Context)
	w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: line, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: callee}}}})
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
	name := strings.TrimSpace(node.Content(w.src))
	return append([]string(nil), w.scope.bindings[name]...)
}

// exprSourcesCall Returns function source nodes for call expressions
func (w *rsFlowWalker) exprSourcesCall(node *sitter.Node) []string {
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return nil
	}
	return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.Context)}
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
	return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: callee, Language: basetypes.LanguageRust, IsResolved: false,
	}, w.em.Context)}
}

// exprSourcesScopedIdentifier Returns scoped identifier sources
func (w *rsFlowWalker) exprSourcesScopedIdentifier(node *sitter.Node) []string {
	name := rsScopedIdentifierName(node, w.src)
	if name != "" {
		if ids, ok := w.scope.bindings[name]; ok {
			return append([]string(nil), ids...)
		}
	}
	return w.exprSourcesNamed(node)
}

// rsLiteralSources Returns Rust literal source nodes
func (w *rsFlowWalker) rsLiteralSources(node *sitter.Node) []string {
	return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguageRust, IsResolved: false}, w.em.Context)}
}

// exprSourcesFirstChild Returns the source of the first named child
func (w *rsFlowWalker) exprSourcesFirstChild(node *sitter.Node) []string {
	if node.NamedChildCount() > 0 {
		return w.exprSources(node.NamedChild(0))
	}
	return nil
}

// exprSourcesField Returns the source of a specified field child node
func (w *rsFlowWalker) exprSourcesField(node *sitter.Node, field string) []string {
	child := node.ChildByFieldName(field)
	if child != nil {
		return w.exprSources(child)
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
		sources = append(sources, w.exprSources(con)...)
	}
	if alt := node.ChildByFieldName("alternative"); alt != nil {
		sources = append(sources, w.exprSources(alt)...)
	}
	return dedupeRsStrings(sources)
}

// exprSourcesMatch Merges match arm value sources
func (w *rsFlowWalker) exprSourcesMatch(node *sitter.Node) []string {
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil && c.Type() == "match_arm" {
			sources = append(sources, w.exprSourcesField(c, "value")...)
		}
	}
	return dedupeRsStrings(sources)
}

// exprSourcesStruct Merges struct field initializer sources
func (w *rsFlowWalker) exprSourcesStruct(node *sitter.Node) []string {
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil && c.Type() == "field_initializer" {
			sources = append(sources, w.exprSourcesField(c, "value")...)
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

func (w *rsFlowWalker) exprSourcesNamed(node *sitter.Node) []string {
	name := rsNodeContent(node, w.src)
	if ids, ok := w.scope.bindings[name]; ok {
		return append([]string(nil), ids...)
	}
	return nil
}

func rsCallTargetName(node *sitter.Node, src []byte) string {
	fn := node.ChildByFieldName("function")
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

func rsScopedIdentifierName(node *sitter.Node, src []byte) string {
	nameNode := node.ChildByFieldName("name")
	if nameNode != nil {
		return strings.TrimSpace(nameNode.Content(src))
	}
	return ""
}

func rsNodeContent(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	return strings.TrimSpace(node.Content(src))
}

func (w *rsFlowWalker) ensureRsLocalNode(name string, line, col int) string {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, IsResolved: false}, w.em.Context)
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguageRust,
		StartCol: col, EndCol: col + len(name),
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: id, To: w.ownerID,
		Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: line,
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	return id
}

func (w *rsFlowWalker) emitRsValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	edge := &basetypes.Edge{
		From: fromID, To: toID,
		Kind: basetypes.EdgeValueFlow, SourceFile: w.filePath, Line: line,
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *rsFlowWalker) handleRsReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" || node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}
	edge := &basetypes.Edge{
		From: basetypes.ToNodeIDWithContext(calleeNode, w.em.Context), To: localID,
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		Meta: map[string]any{basetypes.MetaCalleeTarget: callee},
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func dedupeRsStrings(list []string) []string {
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
