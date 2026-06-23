package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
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
			return []string{string(basetypes.MakeToNodeCALL(callee).ToNodeID())}
		}
	case "member_call_expression":
		callee := w.phpCallTargetName(node)
		if callee != "" {
			return []string{string(basetypes.MakeToNodeCALL(callee).ToNodeID())}
		}
	case "scoped_call_expression":
		callee := w.phpCallTargetName(node)
		if callee != "" {
			return []string{string(basetypes.MakeToNodeCALL(callee).ToNodeID())}
		}
	case "object_creation_expression":
		name := w.extractNewClassName(node)
		if name != "" {
			return []string{string(basetypes.MakeToNodeNEW(name).ToNodeID())}
		}
	case "integer", "float":
		return []string{string(basetypes.MakeToNodeLITERAL(strings.TrimSpace(node.Content(w.src))).ToNodeID())}
	case "string":
		text := node.Content(w.src)
		return []string{string(basetypes.MakeToNodeLITERAL(text).ToNodeID())}
	case "boolean":
		return []string{string(basetypes.MakeToNodeLITERAL(strings.TrimSpace(node.Content(w.src))).ToNodeID())}
	case "null":
		return []string{string(basetypes.MakeToNodeLITERAL("null").ToNodeID())}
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
	id := string(basetypes.MakeToNodeLOCAL(w.ownerID, name, line, w.ownerStartLine).ToNodeID())
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.result.Nodes = append(w.result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString(id), Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguagePHP,
	})
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(id), To: basetypes.NodeString(w.ownerID),
		Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: line,
	})
	return id
}

func (w *phpFlowWalker) emitPhpValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(fromID), To: basetypes.NodeString(toID),
		Kind: basetypes.EdgeValueFlow, SourceFile: w.filePath, Line: line,
	})
}

func (w *phpFlowWalker) handlePhpReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" {
		return
	}
	callee := w.phpCallTargetName(node)
	if callee == "" {
		return
	}
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(w.ownerID), To: basetypes.NodeString(localID),
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		Meta: map[string]any{basetypes.MetaCalleeTarget: callee},
	})
}

func itoaPhp(i int) string {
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
