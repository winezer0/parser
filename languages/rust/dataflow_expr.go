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
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case "field_expression":
		return nil
	case "call_expression":
		callee := rsCallTargetName(node, w.src)
		if callee != "" {
			return []string{string(basetypes.MakeToNodeCALL(callee).ToNodeID())}
		}
	case "scoped_identifier":
		name := rsScopedIdentifierName(node, w.src)
		if name != "" {
			if ids, ok := w.scope.bindings[name]; ok {
				return append([]string(nil), ids...)
			}
		}
		return w.exprSourcesNamed(node)
	case "scoped_type_identifier":
		return w.exprSourcesNamed(node)
	case "integer_literal", "float_literal":
		return []string{string(basetypes.MakeToNodeLITERAL(strings.TrimSpace(node.Content(w.src))).ToNodeID())}
	case "string_literal":
		text := node.Content(w.src)
		return []string{string(basetypes.MakeToNodeLITERAL(text).ToNodeID())}
	case "boolean_literal":
		text := strings.TrimSpace(node.Content(w.src))
		return []string{string(basetypes.MakeToNodeLITERAL(text).ToNodeID())}
	case "char_literal":
		return []string{string(basetypes.MakeToNodeLITERAL(strings.TrimSpace(node.Content(w.src))).ToNodeID())}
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
		return dedupeRsStrings(sources)
	case "unary_expression":
		arg := node.ChildByFieldName("argument")
		if arg != nil {
			return w.exprSources(arg)
		}
	case "if_expression":
		var sources []string
		if con := node.ChildByFieldName("consequence"); con != nil {
			sources = append(sources, w.exprSources(con)...)
		}
		if alt := node.ChildByFieldName("alternative"); alt != nil {
			sources = append(sources, w.exprSources(alt)...)
		}
		return dedupeRsStrings(sources)
	case "match_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() == "match_arm" {
				val := c.ChildByFieldName("value")
				if val != nil {
					sources = append(sources, w.exprSources(val)...)
				}
			}
		}
		return dedupeRsStrings(sources)
	case "block":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			expr := node.NamedChild(i)
			if expr != nil {
				sources = append(sources, w.exprSources(expr)...)
			}
		}
		return dedupeRsStrings(sources)
	case "tuple_expression", "array_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeRsStrings(sources)
	case "struct_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() == "field_initializer" {
				val := c.ChildByFieldName("value")
				if val != nil {
					sources = append(sources, w.exprSources(val)...)
				}
			}
		}
		return dedupeRsStrings(sources)
	case "await_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "try_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "reference_expression":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	case "deref_expression":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	}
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

func (w *rsFlowWalker) ensureRsLocalNode(name string, line int) string {
	id := string(basetypes.MakeToNodeLOCAL(w.ownerID, name, line, w.ownerStartLine).ToNodeID())
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.result.Nodes = append(w.result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString(id), Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguageRust,
	})
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(id), To: basetypes.NodeString(w.ownerID),
		Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: line,
	})
	return id
}

func (w *rsFlowWalker) emitRsValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(fromID), To: basetypes.NodeString(toID),
		Kind: basetypes.EdgeValueFlow, SourceFile: w.filePath, Line: line,
	})
}

func (w *rsFlowWalker) handleRsReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" || node.Type() != "call_expression" {
		return
	}
	callee := rsCallTargetName(node, w.src)
	if callee == "" {
		return
	}
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(w.ownerID), To: basetypes.NodeString(localID),
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		Meta: map[string]any{basetypes.MetaCalleeTarget: callee},
	})
}

func itoaRs(i int) string {
	if i == 0 {
		return "0"
	}
	d := i
	buf := ""
	for d > 0 {
		buf = string(rune('0'+d%10)) + buf
		d /= 10
	}
	return buf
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
