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
		if w.mode == goFlowReturnsTo {
			w.emitReturnsTo(calleeText, lhsLocals, line, cs, queryKey)
			return
		}
		for i, arg := range args {
			if arg == nil {
				continue
			}
			w.walk(arg)
			sources := w.exprSources(arg)
			for _, src := range sources {
				if src == "" {
					continue
				}
				edge := basetypes.MakeEdge(src, calleeToNode, basetypes.EdgeArgOf, w.filePath, line)
				edge.Source = w.calleeRefSource(n)
				edge.Origin = basetypes.OriginASTInferred
				meta := map[string]any{basetypes.MetaArgPosition: i}
				// HTTP semantic calls without LHS are also marked with EdgeArgOf
				if cs.category != "" && len(lhsLocals) == 0 {
					meta[basetypes.MetaSemanticCategory] = cs.category
					meta[basetypes.MetaHelper] = cs.helper
					if queryKey != "" {
						meta[basetypes.MetaQueryKey] = queryKey
					}
				}
				edge.Meta = meta
				w.em.Result.AddEdge(w.em.PrepareEdge(edge))
			}
		}
		for i, lhs := range lhsLocals {
			if lhs == "" {
				continue
			}
			toNode := basetypes.ToNode{ID: lhs, IsResolved: true}
			edge := basetypes.MakeEdge(calleeText, toNode, basetypes.EdgeReturnsTo, w.filePath, line)
			edge.Origin = basetypes.OriginASTInferred
			meta := map[string]any{
				basetypes.MetaReturnsToCall: true, basetypes.MetaCallLine: line,
				basetypes.MetaReturnPosition: i, basetypes.MetaCalleeTarget: calleeText,
			}
			// Additional semantic classification tags
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
				if queryKey != "" {
					meta[basetypes.MetaQueryKey] = queryKey
				}
			}
			edge.Meta = meta
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	} else {
		for _, arg := range args {
			w.walk(arg)
		}
	}
}

// emitReturnsTo records call results assigned to local targets.
func (w *goFlowWalker) emitReturnsTo(calleeText string, lhsLocals []string, line int, cs callSemantics, queryKey string) {
	for i, lhs := range lhsLocals {
		if lhs == "" {
			continue
		}
		toNode := basetypes.ToNode{ID: lhs, IsResolved: true}
		edge := basetypes.MakeEdge(calleeText, toNode, basetypes.EdgeReturnsTo, w.filePath, line)
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = map[string]any{
			basetypes.MetaReturnsToCall: true, basetypes.MetaCallLine: line,
			basetypes.MetaReturnPosition: i, basetypes.MetaCalleeTarget: calleeText,
		}
		if cs.category != "" {
			edge.Meta[basetypes.MetaSemanticCategory] = cs.category
			edge.Meta[basetypes.MetaHelper] = cs.helper
			if queryKey != "" {
				edge.Meta[basetypes.MetaQueryKey] = queryKey
			}
		}
		w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	}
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
				toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: method, PkgName: importPath, Language: basetypes.LanguageGo, IsResolved: true}
				toNode.Name = method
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
	refText := basetypes.ToNodeIDWithContext(ref, w.em.Context)
	if refText == "" {
		return nil
	}
	w.handleCall(n, nil)
	return []string{refText}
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

func (w *goFlowWalker) calleeRefSource(call *sitter.Node) string {
	if call == nil {
		return ""
	}
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return ""
	}
	switch fn.Type() {
	case "identifier", "generic_function":
		return basetypes.SourceUnknown
	case "selector_expression":
		recv := fn.ChildByFieldName("operand")
		if recv != nil && recv.Type() == "identifier" {
			if importPath := w.importPathFor(recv.Content(w.src)); importPath != "" {
				return basetypes.SourceImport
			}
		}
		return basetypes.SourceUnknown
	}
	return ""
}
