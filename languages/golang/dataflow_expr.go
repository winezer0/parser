package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *goFlowWalker) handleCall(n *sitter.Node, lhsLocals []string) {
	if n == nil {
		return
	}
	calleeToNode := w.calleeRef(n)
	if !validCalleeTarget(calleeToNode) {
		for _, arg := range w.callArguments(n) {
			w.walk(arg)
		}
		return
	}
	calleeText := basetypes.ToNodeIDWithContext(calleeToNode, w.em.Context)
	args := w.callArguments(n)
	line := int(n.StartPoint().Row) + 1

	// Semantic classification: detecting HTTP handler body related calling patterns
	fn := n.ChildByFieldName("function")
	cs := classifyCall(fn, w.src)
	// Query parameter accessor: extract key names in advance (cs is a value type and requires independent variables)
	queryKey := ""
	if cs.category == semanticFormValue || cs.category == semanticPathValue ||
		cs.category == semanticHeaderValue || cs.category == semanticQueryGet {
		queryKey = firstGoStringLiteralArg(n, w.src)
	}

	if calleeText != "" {
		if w.mode == goFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeText, line) {
			return
		}
		baseComplete := true
		for i, arg := range args {
			if arg == nil {
				continue
			}
			w.walk(arg)
			sources := w.flowSources(arg)
			if w.mode == goFlowBase && len(sources) == 0 && arg.Type() != "identifier" && arg.Type() != "selector_expression" && arg.Type() != "parenthesized_expression" {
				baseComplete = false
			}
			for _, src := range sources {
				if src == "" {
					continue
				}
				if w.mode != goFlowBase {
					w.emitCallArgument(src, calleeToNode, line, i, w.calleeRefClassification(n), cs, queryKey, len(lhsLocals) == 0)
				}
			}
		}
		if w.mode == goFlowBase && w.facts != nil {
			fact := basetypes.CallFact{
				Caller: w.ownerID, Callee: calleeText, CalleeNode: calleeToNode,
				CallClassification: w.calleeRefClassification(n), CallLine: line, BaseComplete: baseComplete,
				Semantic: basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper, QueryKey: queryKey},
			}
			for i, arg := range args {
				if sources := w.simpleExprSources(arg); len(sources) > 0 {
					for _, source := range sources {
						fact.Arguments = append(fact.Arguments, source)
						fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{
							Source: source, Position: i, Meta: goCallArgumentMeta(cs, queryKey, len(lhsLocals) == 0),
						})
					}
				}
			}
			for i, lhs := range lhsLocals {
				if lhs != "" {
					fact.ResultTargets = append(fact.ResultTargets, lhs)
					fact.ResultFacts = append(fact.ResultFacts, basetypes.CallResultFact{Target: lhs, Position: i})
				}
			}
			w.facts.AddCall(fact)
		}
	} else {
		for _, arg := range args {
			w.walk(arg)
		}
	}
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
	if w.mode == goFlowFull && len(w.simpleExprSources(n)) > 0 {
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
	case "identifier", "selector_expression":
		return w.exprSources(n)
	case "parenthesized_expression":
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
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return basetypes.ToNode{}
	}
	switch fn.Type() {
	case "identifier":
		name := fn.Content(w.src)
		if name == "" {
			return basetypes.ToNode{}
		}
		return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false}
	case "selector_expression":
		recv := fn.ChildByFieldName("operand")
		field := fn.ChildByFieldName("field")
		if field == nil {
			return basetypes.ToNode{}
		}
		method := field.Content(w.src)
		if method == "" {
			return basetypes.ToNode{}
		}
		if recv != nil && recv.Type() == "identifier" {
			if importPath := w.importPathFor(recv.Content(w.src)); importPath != "" {
				toNode := basetypes.ToNode{
					NodeKind: basetypes.KindFunction, Name: method, PkgName: importPath,
					FilePath: w.filePath, StartLine: int(call.StartPoint().Row) + 1, StartCol: int(call.StartPoint().Column), ScopeID: parserContextScopeID(w.em.Context),
					Language: basetypes.LanguageGo, IsResolved: false,
				}
				return toNode
			}
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: method, Language: basetypes.LanguageGo, IsResolved: false}
		toNode.Name = method
		return toNode
	case "generic_function":
		for i := 0; i < int(fn.NamedChildCount()); i++ {
			c := fn.NamedChild(i)
			if c == nil {
				continue
			}
			if c.Type() == "identifier" {
				name := c.Content(w.src)
				if name != "" {
					return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false}
				}
			}
			if c.Type() == "selector_expression" {
				field := c.ChildByFieldName("field")
				if field != nil {
					if name := field.Content(w.src); name != "" {
						toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: name, Language: basetypes.LanguageGo, IsResolved: false}
						toNode.Name = name
						return toNode
					}
				}
			}
		}
	}
	return basetypes.ToNode{}
}

// exprSources Data flow source IDs for evaluation expressions
func (w *goFlowWalker) exprSources(n *sitter.Node) []string {
	if n == nil {
		return nil
	}
	switch n.Type() {
	case "identifier":
		return w.exprSourcesIdentifier(n)
	case "selector_expression":
		return w.exprSourcesSelector(n)
	case "call_expression":
		return w.exprSourcesCall(n)
	case "parenthesized_expression":
		return w.exprSourcesFirstNonEmptyChild(n)
	case "unary_expression":
		return w.exprSourcesField(n, "operand")
	case "binary_expression":
		return w.exprSourcesBinary(n)
	case "type_assertion_expression":
		return w.exprSourcesField(n, "operand")
	case "type_conversion_expression":
		return w.exprSourcesField(n, "operand")
	case "index_expression", "slice_expression":
		return w.exprSourcesField(n, "operand")
	case "composite_literal":
		return w.exprSourcesAllChildren(n)
	case "keyed_element", "literal_element":
		return w.exprSourcesFirstNonEmptyChild(n)
	case "func_literal":
		return nil
	}
	return nil
}

// exprSourcesIdentifier returns the data stream sources of Go identifiers
func (w *goFlowWalker) exprSourcesIdentifier(n *sitter.Node) []string {
	name := n.Content(w.src)
	if name == "" || name == "_" || isGoBuiltinOrKeyword(name) {
		return nil
	}
	if bindings, ok := w.scope.bindings[name]; ok {
		out := make([]string, len(bindings))
		copy(out, bindings)
		return out
	}
	return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false}, w.em.Context)}
}

// exprSourcesSelector returns the data flow source of the selector expression
func (w *goFlowWalker) exprSourcesSelector(n *sitter.Node) []string {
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
		if importPath := w.importPathFor(operand.Content(w.src)); importPath != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fieldName, PkgName: importPath, QualName: "extern", IsResolved: false}, w.em.Context)}
		}
	}
	return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fieldName, QualName: "*", IsResolved: false}, w.em.Context)}
}

// exprSourcesCall returns the data flow sources of the calling expression, preserving call-side side effects
func (w *goFlowWalker) exprSourcesCall(n *sitter.Node) []string {
	ref := w.calleeRef(n)
	if !validCalleeTarget(ref) {
		return nil
	}
	refText := basetypes.ToNodeIDWithContext(ref, w.em.Context)
	if refText == "" {
		return nil
	}
	w.handleCall(n, nil)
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
	call := goUnderlyingCallExpression(n)
	if call == nil {
		return w.flowSources(n)
	}
	callee := w.calleeRef(call)
	if !validCalleeTarget(callee) {
		return w.flowSources(n)
	}
	return []string{basetypes.ToNodeIDWithContext(callee, w.em.Context)}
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

func (w *goFlowWalker) emitValueFlow(src, dst string, line int) {
	if src == "" || dst == "" || src == dst {
		return
	}
	if !strings.Contains(src, "::") && !strings.Contains(src, "#") {
		return
	}
	edge := &basetypes.Edge{
		From: src, To: dst, Kind: basetypes.EdgeValueFlow,
		SourceFile: w.filePath, Line: line, Origin: basetypes.OriginASTResolved,
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
}

func (w *goFlowWalker) importPathFor(name string) string {
	if name == "" || w.imports == nil {
		return ""
	}
	return w.imports[name]
}

func (w *goFlowWalker) calleeRefClassification(call *sitter.Node) basetypes.TargetClassification {
	if call == nil {
		return basetypes.TargetClassification{}
	}
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return basetypes.TargetClassification{}
	}
	switch fn.Type() {
	case "identifier", "generic_function":
		return basetypes.UnresolvedTargetClassification()
	case "selector_expression":
		recv := fn.ChildByFieldName("operand")
		if recv != nil && recv.Type() == "identifier" {
			if importPath := w.importPathFor(recv.Content(w.src)); importPath != "" {
				return basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
			}
		}
		return basetypes.UnresolvedTargetClassification()
	}
	return basetypes.TargetClassification{}
}
