package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *csFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case "member_access_expression":
		id, _ := w.resolveFieldAccess(node)
		if id != "" {
			return []string{id}
		}
	case "parenthesized_expression", "await_expression", "conditional_access_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "cast_expression", "as_expression", "is_expression":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "type", "type_arguments":
				continue
			default:
				return w.exprSources(child)
			}
		}
	case "invocation_expression":
		callee := csCallTarget(node, w.src)
		if callee.Name != "" {
			return []string{string(basetypes.MakeToNodeCALL(callee.Name).ToNodeID())}
		}
	case "object_creation_expression":
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			return []string{string(basetypes.MakeToNodeNEW(normalizeCSharpTypeName(typeNode.Content(w.src))).ToNodeID())}
		}
	case "element_access_expression":
		expr := node.ChildByFieldName("expression")
		if expr != nil {
			return w.exprSources(expr)
		}
	case "binary_expression", "is_pattern_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "ternary_expression":
		var sources []string
		if con := node.ChildByFieldName("consequence"); con != nil {
			sources = append(sources, w.exprSources(con)...)
		}
		if alt := node.ChildByFieldName("alternative"); alt != nil {
			sources = append(sources, w.exprSources(alt)...)
		}
		return dedupeStrings(sources)
	case "prefix_unary_expression", "postfix_unary_expression":
		arg := node.ChildByFieldName("operand")
		if arg != nil {
			return w.exprSources(arg)
		}
	case "spread_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "interpolated_string_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "interpolation":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "initializer_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "integer_literal", "real_literal", "string_literal", "character_literal":
		return []string{string(basetypes.MakeToNodeLITERAL(strings.TrimSpace(node.Content(w.src))).ToNodeID())}
	case "boolean_literal":
		return []string{string(basetypes.MakeToNodeLITERAL(strings.TrimSpace(node.Content(w.src))).ToNodeID())}
	case "null_literal":
		return []string{string(basetypes.MakeToNodeLITERAL("null").ToNodeID())}
	case "predefined_type":
		return nil
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

type csCallTargetInfo struct {
	Name string
	ID   string
}

func csCallTarget(node *sitter.Node, src []byte) csCallTargetInfo {
	function := node.ChildByFieldName("function")
	if function == nil {
		return csCallTargetInfo{}
	}
	switch function.Type() {
	case "identifier":
		return csCallTargetInfo{Name: strings.TrimSpace(function.Content(src))}
	case "member_access_expression":
		nameNode := function.ChildByFieldName("name")
		if nameNode != nil {
			return csCallTargetInfo{Name: strings.TrimSpace(nameNode.Content(src))}
		}
	}
	if n := function.NamedChildCount(); n > 0 {
		return csCallTargetInfo{Name: strings.TrimSpace(function.NamedChild(int(n) - 1).Content(src))}
	}
	return csCallTargetInfo{Name: strings.TrimSpace(function.Content(src))}
}

func (w *csFlowWalker) resolveFieldAccess(node *sitter.Node) (string, string) {
	receiverType, name := w.resolveFieldReference(node)
	if receiverType == "" || name == "" {
		return "", ""
	}
	field := w.fieldIndex[receiverType+"::"+name]
	if field.id != "" {
		return string(field.id), receiverType
	}
	return "", ""
}

func (w *csFlowWalker) resolveFieldReference(node *sitter.Node) (string, string) {
	if node == nil || node.Type() != "member_access_expression" {
		return "", ""
	}
	receiverNode := node.ChildByFieldName("expression")
	nameNode := node.ChildByFieldName("name")
	if receiverNode == nil || nameNode == nil {
		return "", ""
	}
	receiverType := w.resolveExprType(receiverNode)
	if receiverType == "" {
		return "", ""
	}
	name := strings.TrimSpace(nameNode.Content(w.src))
	return receiverType, name
}

func (w *csFlowWalker) resolveExprType(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "this", "base":
		return w.ownerReceiver
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		if name == "" {
			return ""
		}
		if typeName := w.scope.types[name]; typeName != "" {
			return typeName
		}
		return name
	case "member_access_expression":
		_, receiverType := w.resolveFieldAccess(node)
		return receiverType
	case "invocation_expression":
		return w.inferReturnType(node)
	case "object_creation_expression":
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			return normalizeCSharpTypeName(typeNode.Content(w.src))
		}
	case "cast_expression", "as_expression":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Type() == "type" {
				return normalizeCSharpTypeName(child.Content(w.src))
			}
		}
	}
	return ""
}

func (w *csFlowWalker) inferReturnType(node *sitter.Node) string {
	if node == nil || node.Type() != "invocation_expression" {
		return ""
	}
	callee := csCallTarget(node, w.src)
	if callee.Name == "" {
		return ""
	}
	methods := buildCSharpMethodInfoIndex(w.result)
	function := node.ChildByFieldName("function")
	if function == nil || function.Type() != "member_access_expression" {
		recv := w.ownerReceiver
		if recv != "" {
			if m := methods[recv+"::"+callee.Name]; m.returnType != "" {
				return m.returnType
			}
		}
		return ""
	}
	receiverNode := function.ChildByFieldName("expression")
	receiverType := w.resolveExprType(receiverNode)
	if receiverType == "" {
		return ""
	}
	if m := methods[receiverType+"::"+callee.Name]; m.returnType != "" {
		return m.returnType
	}
	return ""
}

func (w *csFlowWalker) ensureParamNode(paramID, name string, line int) {
	for _, node := range w.result.Nodes {
		if string(node.ID) == paramID {
			return
		}
	}
	w.result.Nodes = append(w.result.Nodes, &basetypes.Node{
		ID:        basetypes.NodeString(paramID),
		Kind:      basetypes.KindParam,
		Name:      name,
		FilePath:  w.filePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguageCSharp,
	})
	w.result.Edges = append(w.result.Edges, basetypes.MakeEdge(basetypes.NodeString(paramID), basetypes.ToNode{ID: basetypes.NodeString(w.ownerID), IsResolved: true}, basetypes.EdgeMemberOf, w.filePath, line))
}

func (w *csFlowWalker) ensureLocalNode(name string, line int) string {
	id := csLocalNodeID(w.ownerID, name, line, w.ownerStartLine)
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.result.Nodes = append(w.result.Nodes, &basetypes.Node{
		ID:        basetypes.NodeString(id),
		Kind:      basetypes.KindLocal,
		Name:      name,
		FilePath:  w.filePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguageCSharp,
	})
	w.result.Edges = append(w.result.Edges, basetypes.MakeEdge(basetypes.NodeString(id), basetypes.ToNode{ID: basetypes.NodeString(w.ownerID), IsResolved: true}, basetypes.EdgeMemberOf, w.filePath, line))
	return id
}

func (w *csFlowWalker) emitValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	w.result.Edges = append(w.result.Edges, basetypes.MakeEdge(basetypes.NodeString(fromID), basetypes.ToNode{ID: basetypes.NodeString(toID), IsResolved: true}, basetypes.EdgeValueFlow, w.filePath, line))
}

func csLocalNodeID(ownerID, name string, line, ownerStartLine int) string {
	return string(basetypes.MakeToNodeLOCAL(ownerID, name, line, ownerStartLine).ToNodeID())
}

func (w *csFlowWalker) handleReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" {
		return
	}
	if node.Type() != "invocation_expression" {
		return
	}
	callee := csCallTarget(node, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	edge := basetypes.MakeEdge(basetypes.NodeString(w.ownerID), basetypes.ToNode{ID: basetypes.NodeString(localID), IsResolved: true}, basetypes.EdgeReturnsTo, w.filePath, line)
	edge.Meta = map[string]any{basetypes.MetaCalleeTarget: callee.Name}
	w.result.Edges = append(w.result.Edges, edge)
}

func dedupeStrings(list []string) []string {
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
