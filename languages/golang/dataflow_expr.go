package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// goContainsIndexedAccess marks collapsed element relations as non-authoritative.
func goContainsIndexedAccess(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	if n.Type() == "index_expression" || n.Type() == "slice_expression" {
		return true
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		if goContainsIndexedAccess(n.NamedChild(i)) {
			return true
		}
	}
	return false
}

func goIndexedCandidateMeta(candidate bool) map[string]any {
	if candidate {
		return map[string]any{basetypes.MetaCandidate: true}
	}
	return nil
}

// receiverType resolves a direct receiver identifier in the current callable scope.
func (w *goFlowWalker) receiverType(receiver string) string {
	return resolveReceiverTypeWithParams(receiver, w.tenv, w.paramsByFunc, w.ownerID)
}

// validCalleeTarget reports whether a call has enough structure for call and
// argument edges. Unnamed function literals and unsupported call expressions
// must not produce an empty-kind ToNode endpoint.
func validCalleeTarget(target basetypes.ToNode) bool {
	if target.NodeKind == "" {
		return false
	}
	return target.ID != "" || target.Name != "" || target.Method != ""
}

// flowSources returns sources owned by the current value-flow stage.
func (w *goFlowWalker) flowSources(n *sitter.Node) []string {
	if n == nil {
		return nil
	}
	if w.mode == goFlowBase {
		return w.simpleExprSources(n)
	}
	if sources := w.opaqueIdentifierRead(n); len(sources) > 0 {
		return sources
	}
	if w.mode == goFlowFull && w.facts != nil && w.facts.Collected && len(w.simpleExprSources(n)) > 0 {
		return nil
	}
	return w.exprSources(n)
}

// simpleExprSources returns only direct identifier and selector sources for BaseValueFlow.
func (w *goFlowWalker) simpleExprSources(n *sitter.Node) []string {
	if n == nil {
		return nil
	}
	switch n.Type() {
	case "identifier", basetypes.GoNilLiteral, "selector_expression":
		return w.exprSources(n)
	case "parenthesized_expression", operationSyntaxVariadicArgument:
		return w.simpleExprSourcesFirstChild(n)
	default:
		return nil
	}
}

// simpleExprSourcesFirstChild returns the first direct source in a parenthesized expression.
func (w *goFlowWalker) simpleExprSourcesFirstChild(n *sitter.Node) []string {
	for i := 0; i < int(n.NamedChildCount()); i++ {
		if sources := w.simpleExprSources(n.NamedChild(i)); len(sources) > 0 {
			return sources
		}
	}
	return nil
}

func (w *goFlowWalker) callArguments(call *sitter.Node) []*sitter.Node {
	if call == nil {
		return nil
	}
	if w.isGenericFunctionCall(call) {
		if operand := call.ChildByFieldName("operand"); operand != nil {
			return []*sitter.Node{operand}
		}
		return nil
	}
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	out := make([]*sitter.Node, 0, args.NamedChildCount())
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

// calleeRef returns the ToNode representation of the call target
func (w *goFlowWalker) calleeRef(call *sitter.Node) basetypes.ToNode {
	if call == nil {
		return basetypes.ToNode{}
	}
	if w.isGenericFunctionCall(call) {
		// The predicate already validates both type nodes before accepting this form.
		genericType := call.ChildByFieldName("type")
		base := genericType.ChildByFieldName("type")
		name := base.Content(w.src)
		if name == "" {
			return basetypes.ToNode{}
		}
		return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false}
	}
	fn := goCallableBase(call.ChildByFieldName("function"))
	if fn == nil {
		return basetypes.ToNode{}
	}
	if id := w.boundCallableID(fn); id != "" {
		return w.em.Result.EndpointIdentity(id)
	}
	switch fn.Type() {
	case "identifier", "type_identifier":
		name := fn.Content(w.src)
		if name == "" {
			return basetypes.ToNode{}
		}
		return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false}
	case "selector_expression", "qualified_type":
		recv := fn.ChildByFieldName("operand")
		field := fn.ChildByFieldName("field")
		if fn.Type() == "qualified_type" {
			recv, field = fn.ChildByFieldName("package"), fn.ChildByFieldName("name")
		}
		if field == nil {
			return basetypes.ToNode{}
		}
		method := field.Content(w.src)
		if method == "" {
			return basetypes.ToNode{}
		}
		if recv != nil && (recv.Type() == "identifier" || recv.Type() == "package_identifier") {
			if importPath := w.importPathFor(recv); importPath != "" {
				toNode := basetypes.ToNode{
					NodeKind: basetypes.KindFunction, Name: method, PkgName: importPath,
					FilePath: w.filePath, StartLine: int(call.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), ScopeID: w.em.ScopeID(),
					Language: basetypes.LanguageGo, IsResolved: false,
				}
				return toNode
			}
		}
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindMethod, Name: method, Method: method,
			FilePath: w.filePath, StartLine: int(call.StartPoint().Row) + 1,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), ScopeID: w.em.ScopeID(),
			Language: basetypes.LanguageGo, IsResolved: false,
		}
		return toNode
	}
	return basetypes.ToNode{}
}

// exprSources Data flow source IDs for evaluation expressions
func (w *goFlowWalker) exprSources(n *sitter.Node) []string {
	if n == nil {
		return nil
	}
	switch n.Type() {
	case "identifier", basetypes.GoNilLiteral:
		return w.exprSourcesIdentifier(n)
	case "selector_expression":
		return w.exprSourcesSelector(n)
	case "call_expression":
		return w.exprSourcesCall(n)
	case "parenthesized_expression", operationSyntaxVariadicArgument:
		return w.exprSourcesFirstNonEmptyChild(n)
	case "unary_expression":
		if values, ok := w.receiveChannelValue(n); ok {
			return values
		}
		return w.exprSourcesField(n, "operand")
	case "binary_expression":
		return w.exprSourcesBinary(n)
	case "type_assertion_expression":
		return w.exprSourcesField(n, "operand")
	case "type_conversion_expression":
		if w.isGenericFunctionCall(n) {
			return w.exprSourcesCall(n)
		}
		return w.exprSourcesField(n, "operand")
	case "index_expression":
		if values, ok := w.readAccess(n); ok {
			return values
		}
		return w.exprSourcesField(n, "operand")
	case "slice_expression":
		return w.exprSourcesField(n, "operand")
	case "composite_literal":
		return w.exprSourcesAllChildren(n)
	case "literal_value":
		return w.exprSourcesAllChildren(n)
	case "keyed_element":
		return w.exprSourcesField(n, "value")
	case "literal_element":
		return w.exprSourcesFirstNonEmptyChild(n)
	case "func_literal":
		if id := w.literalCallableID(n); w.mode == goFlowFull && id != "" {
			return []string{id}
		}
		return nil
	}
	return nil
}

// exprSourcesIdentifier returns the data stream sources of Go identifiers
func (w *goFlowWalker) exprSourcesIdentifier(n *sitter.Node) []string {
	if sources := w.opaqueIdentifierRead(n); len(sources) > 0 {
		return sources
	}
	name := n.Content(w.src)
	if name == "" || name == "_" {
		return nil
	}
	if bindings := w.identifierValues(n); len(bindings) > 0 {
		out := make([]string, len(bindings))
		copy(out, bindings)
		return out
	}
	if isGoBuiltinOrKeyword(name) {
		return nil
	}
	return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false})}
}

// exprSourcesSelector returns the data flow source of the selector expression
func (w *goFlowWalker) exprSourcesSelector(n *sitter.Node) []string {
	if values, ok := w.readAccess(n); ok {
		return values
	}
	field := n.ChildByFieldName("field")
	if field == nil {
		return nil
	}
	fieldName := field.Content(w.src)
	if fieldName == "" {
		return nil
	}
	operand := n.ChildByFieldName("operand")
	if operand != nil && operand.Type() == "identifier" {
		if importPath := w.importPathFor(operand); importPath != "" {
			return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fieldName, PkgName: importPath, QualName: "extern", IsResolved: false})}
		}
	}
	return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fieldName, QualName: "*", IsResolved: false})}
}

// exprSourcesCall returns the data flow sources of the calling expression, preserving call-side side effects
func (w *goFlowWalker) exprSourcesCall(n *sitter.Node) []string {
	ref := w.calleeRef(n)
	if !validCalleeTarget(ref) {
		return nil
	}
	refText := w.em.ToNodeID(ref)
	if refText == "" {
		return nil
	}
	w.handleCall(n, nil, true)
	if w.mode == goFlowFull {
		return []string{w.nestedCallResult(n, ref)}
	}
	return []string{refText}
}

// goUnderlyingCallExpression returns the call that provides the value of a
// wrapped expression such as source().Field or (source()).
func goUnderlyingCallExpression(n *sitter.Node) *sitter.Node {
	if n == nil {
		return nil
	}
	switch n.Type() {
	case "call_expression":
		return n
	case "parenthesized_expression", "selector_expression", "index_expression", "slice_expression", "type_assertion_expression", "type_conversion_expression":
		for _, field := range []string{"operand", "expression"} {
			if child := n.ChildByFieldName(field); child != nil {
				if call := goUnderlyingCallExpression(child); call != nil {
					return call
				}
			}
		}
		if n.NamedChildCount() > 0 {
			return goUnderlyingCallExpression(n.NamedChild(0))
		}
	}
	return nil
}

// returnSources preserves the callable target for return source().Field and
// other expressions whose value is produced by a nested call.
func (w *goFlowWalker) returnSources(n *sitter.Node) []string {
	if n != nil && n.Type() == "func_literal" {
		// Returned literal identity is owned by the callable-binding stage.
		return nil
	}
	call := goUnderlyingCallExpression(n)
	if call == nil {
		return w.flowSources(n)
	}
	callee := w.calleeRef(call)
	if !validCalleeTarget(callee) {
		return w.flowSources(n)
	}
	return []string{w.em.ToNodeID(callee)}
}

// exprSourcesFirstNonEmptyChild returns the first non-empty subexpression source
func (w *goFlowWalker) exprSourcesFirstNonEmptyChild(n *sitter.Node) []string {
	for i := 0; i < int(n.NamedChildCount()); i++ {
		if r := w.exprSources(n.NamedChild(i)); len(r) > 0 {
			return r
		}
	}
	return nil
}

// exprSourcesField returns the source of the child node of the specified field
func (w *goFlowWalker) exprSourcesField(n *sitter.Node, field string) []string {
	child := n.ChildByFieldName(field)
	if child == nil {
		return nil
	}
	return w.exprSources(child)
}

// exprSourcesBinary combines left and right sources of binary expressions
func (w *goFlowWalker) exprSourcesBinary(n *sitter.Node) []string {
	var out []string
	out = append(out, w.exprSources(n.ChildByFieldName("left"))...)
	out = append(out, w.exprSources(n.ChildByFieldName("right"))...)
	return out
}

// exprSourcesAllChildren merges all named child sources
func (w *goFlowWalker) exprSourcesAllChildren(n *sitter.Node) []string {
	var out []string
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c != nil {
			out = append(out, w.exprSources(c)...)
		}
	}
	return out
}
