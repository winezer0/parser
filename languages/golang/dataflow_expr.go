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
	calleeText := calleeToNode.ToNodeID()
	args := w.callArguments(n)
	line := int(n.StartPoint().Row) + 1

	// 语义分类：检测 HTTP handler body 相关调用模式
	fn := n.ChildByFieldName("function")
	cs := classifyCall(fn, w.src)
	// 查询参数访问器：提前提取键名（cs 是值类型，需独立变量）
	queryKey := ""
	if cs.category == semanticFormValue || cs.category == semanticPathValue ||
		cs.category == semanticHeaderValue || cs.category == semanticQueryGet {
		queryKey = firstGoStringLiteralArg(n, w.src)
	}

	if calleeText != "" {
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
				// 无 LHS 的 HTTP 语义调用也标记 EdgeArgOf
				if cs.category != "" && len(lhsLocals) == 0 {
					meta[basetypes.MetaSemanticCategory] = cs.category
					meta[basetypes.MetaHelper] = cs.helper
					if queryKey != "" {
						meta[basetypes.MetaQueryKey] = queryKey
					}
				}
				edge.Meta = meta
				w.em.AddEdgeObj(edge)
			}
		}
		for i, lhs := range lhsLocals {
			if lhs == "" {
				continue
			}
			callTarget := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: calleeText, IsResolved: false}
			toNode := basetypes.ToNode{ID: lhs, IsResolved: true}
			edge := basetypes.MakeEdge(callTarget.ToNodeID(), toNode, basetypes.EdgeReturnsTo, w.filePath, line)
			edge.Origin = basetypes.OriginASTInferred
			meta := map[string]any{
				"returns_to_call": true, "call_line": line,
				basetypes.MetaReturnPosition: i, basetypes.MetaCalleeTarget: calleeText,
			}
			// 附加语义分类标签
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
				if queryKey != "" {
					meta[basetypes.MetaQueryKey] = queryKey
				}
			}
			edge.Meta = meta
			w.em.AddEdgeObj(edge)
		}
	} else {
		for _, arg := range args {
			w.walk(arg)
		}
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

// calleeRef 返回调用目标的 ToNode 表示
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

// exprSources 计算表达式的数据流源 ID
func (w *goFlowWalker) exprSources(n *sitter.Node) []string {
	if n == nil {
		return nil
	}
	switch n.Type() {
	case "identifier":
		name := n.Content(w.src)
		if name == "" || name == "_" {
			return nil
		}
		if isGoBuiltinOrKeyword(name) {
			return nil
		}
		if bindings, ok := w.scope.bindings[name]; ok {
			out := make([]string, len(bindings))
			copy(out, bindings)
			return out
		}
		if _, ok := w.topLevelFuncs[name]; ok {
			return []string{basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false}.ToNodeID()}
		}
		return []string{basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageGo, IsResolved: false}.ToNodeID()}
	case "selector_expression":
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
				return []string{basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fieldName, PkgName: importPath, QualName: "extern", IsResolved: false}.ToNodeID()}
			}
		}
		return []string{basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: fieldName, QualName: "*", IsResolved: false}.ToNodeID()}
	case "call_expression":
		ref := w.calleeRef(n)
		refText := ref.ToNodeID()
		if refText == "" {
			return nil
		}
		w.handleCall(n, nil)
		return []string{refText}
	case "parenthesized_expression":
		for i := 0; i < int(n.NamedChildCount()); i++ {
			if r := w.exprSources(n.NamedChild(i)); len(r) > 0 {
				return r
			}
		}
		return nil
	case "unary_expression":
		operand := n.ChildByFieldName("operand")
		if operand == nil {
			return nil
		}
		return w.exprSources(operand)
	case "binary_expression":
		left := n.ChildByFieldName("left")
		right := n.ChildByFieldName("right")
		var out []string
		out = append(out, w.exprSources(left)...)
		out = append(out, w.exprSources(right)...)
		return out
	case "type_assertion_expression":
		operand := n.ChildByFieldName("operand")
		if operand != nil {
			return w.exprSources(operand)
		}
	case "type_conversion_expression":
		operand := n.ChildByFieldName("operand")
		if operand != nil {
			return w.exprSources(operand)
		}
	case "index_expression", "slice_expression":
		operand := n.ChildByFieldName("operand")
		if operand != nil {
			return w.exprSources(operand)
		}
	case "composite_literal":
		var out []string
		for i := 0; i < int(n.NamedChildCount()); i++ {
			c := n.NamedChild(i)
			if c != nil {
				out = append(out, w.exprSources(c)...)
			}
		}
		return out
	case "keyed_element", "literal_element":
		for i := 0; i < int(n.NamedChildCount()); i++ {
			c := n.NamedChild(i)
			if c != nil {
				if r := w.exprSources(c); len(r) > 0 {
					return r
				}
			}
		}
	case "func_literal":
		return nil
	}
	return nil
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
	w.em.AddEdgeObj(edge)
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
