package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *TSHandler) buildTSFieldInfoIndex(result *basetypes.ExtractionResult) tsFieldInfoIndex {
	index := make(tsFieldInfoIndex)
	if result != nil && result.FileFactIndex != nil {
		for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
			for _, node := range nodes {
				if node == nil || node.Kind != basetypes.KindField {
					continue
				}
				receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
				if receiver == "" || node.Name == "" {
					continue
				}
				fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
				isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
				index[receiver+"::"+node.Name] = tsFieldInfo{id: node.ID, fieldType: normalizeTypeName(fieldType), isStatic: isStatic}
			}
		}
		return index
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || node.Name == "" {
			continue
		}
		fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
		isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
		index[receiver+"::"+node.Name] = tsFieldInfo{id: node.ID, fieldType: normalizeTypeName(fieldType), isStatic: isStatic}
	}
	return index
}

func findTSOwnerReceiver(result *basetypes.ExtractionResult, ownerID string) string {
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(ownerID)
	}
	for _, node := range result.Nodes {
		if node.ID != ownerID {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		return receiver
	}
	return ""
}

func tsIsPatternNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "array_pattern", "object_pattern", "pair_pattern", "object_assignment_pattern", "assignment_pattern", "shorthand_property_identifier_pattern":
		return true
	default:
		return false
	}
}

func tsIsReadableMemberAccess(node *sitter.Node) bool {
	if !tsIsMemberLikeAccess(node) {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return true
	}
	if parent.Type() == "call_expression" {
		function := parent.ChildByFieldName("function")
		if function != nil && function.Equal(node) {
			return false
		}
	}
	if parent.Type() == "assignment_expression" || parent.Type() == "augmented_assignment_expression" {
		left := parent.ChildByFieldName("left")
		if left != nil && left.Equal(node) {
			return false
		}
	}
	if parent.Type() == "update_expression" {
		return false
	}
	return true
}

func tsIsWritableMemberAccess(node *sitter.Node) bool {
	if !tsIsMemberLikeAccess(node) {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return false
	}
	if parent.Type() == "assignment_expression" || parent.Type() == "augmented_assignment_expression" {
		left := parent.ChildByFieldName("left")
		return left != nil && left.Equal(node)
	}
	if parent.Type() == "update_expression" {
		arg := parent.ChildByFieldName("argument")
		return arg != nil && arg.Equal(node)
	}
	return false
}

func tsIsMemberLikeAccess(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "member_expression":
		return node.ChildByFieldName("object") != nil && node.ChildByFieldName("property") != nil
	case "subscript_expression":
		return node.ChildByFieldName("object") != nil && node.ChildByFieldName("index") != nil
	default:
		return false
	}
}

func tsUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "call_expression":
		return node
	case "parenthesized_expression", "await_expression", "non_null_expression", "yield_expression", "instantiation_expression":
		if node.NamedChildCount() > 0 {
			return tsUnderlyingCallExpression(node.NamedChild(0))
		}
	case "member_expression", "subscript_expression":
		return tsUnderlyingCallExpression(node.ChildByFieldName("object"))
	case "as_expression", "satisfies_expression", "type_assertion":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "type", "type_arguments":
				continue
			default:
				return tsUnderlyingCallExpression(child)
			}
		}
	}
	return nil
}

// tsReturnCallExpressions returns every call that can supply a return value.
// Conditional returns retain one returns_to edge per branch.
func tsReturnCallExpressions(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "call_expression":
		return []*sitter.Node{node}
	case "parenthesized_expression", "await_expression", "non_null_expression", "yield_expression", "instantiation_expression":
		if node.NamedChildCount() > 0 {
			return tsReturnCallExpressions(node.NamedChild(0))
		}
	case "member_expression", "subscript_expression":
		return tsReturnCallExpressions(node.ChildByFieldName("object"))
	case "as_expression", "satisfies_expression", "type_assertion":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child == nil || child.Type() == "type" || child.Type() == "type_arguments" {
				continue
			}
			return tsReturnCallExpressions(child)
		}
	case "ternary_expression", "conditional_expression":
		var calls []*sitter.Node
		calls = append(calls, tsReturnCallExpressions(node.ChildByFieldName("consequence"))...)
		calls = append(calls, tsReturnCallExpressions(node.ChildByFieldName("alternative"))...)
		return calls
	}
	return nil
}

func tsBinaryOperatorAllowsValueFlow(node *sitter.Node, src []byte) bool {
	if node == nil || node.Type() != "binary_expression" {
		return false
	}
	operator := node.ChildByFieldName("operator")
	if operator == nil {
		return false
	}
	switch strings.TrimSpace(operator.Content(src)) {
	case "+", "&&", "||", "??":
		return true
	default:
		return false
	}
}

func tsUnaryOperatorAllowsValueFlow(node *sitter.Node, src []byte) bool {
	if node == nil || node.Type() != "unary_expression" {
		return false
	}
	operator := node.ChildByFieldName("operator")
	if operator == nil {
		return false
	}
	switch strings.TrimSpace(operator.Content(src)) {
	case "+", "-", "!", "~":
		return true
	default:
		return false
	}
}

func tsStringLiteralFieldName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	if len(text) < 2 {
		return ""
	}
	if (text[0] == '"' && text[len(text)-1] == '"') || (text[0] == '\'' && text[len(text)-1] == '\'') {
		return strings.TrimSpace(text[1 : len(text)-1])
	}
	return ""
}

func tsParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "required_parameter", "optional_parameter":
		pattern := node.ChildByFieldName("pattern")
		if pattern == nil {
			break
		}
		switch pattern.Type() {
		case "identifier":
			return strings.TrimSpace(pattern.Content(src))
		case "rest_pattern":
			for i := 0; i < int(pattern.NamedChildCount()); i++ {
				c := pattern.NamedChild(i)
				if c != nil && c.Type() == "identifier" {
					return strings.TrimSpace(c.Content(src))
				}
			}
		case "assignment_pattern":
			// foo = default — return the name, drop default value
			if left := pattern.ChildByFieldName("left"); left != nil {
				return strings.TrimSpace(left.Content(src))
			}
		}
		// Fallback: scan children for identifier
		for i := 0; i < int(pattern.NamedChildCount()); i++ {
			c := pattern.NamedChild(i)
			if c != nil && c.Type() == "identifier" {
				return strings.TrimSpace(c.Content(src))
			}
		}
	case "identifier":
		return strings.TrimSpace(node.Content(src))
	}
	return ""
}

func tsParamTypeName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "required_parameter", "optional_parameter":
		typeNode := node.ChildByFieldName("type")
		if typeNode == nil {
			return ""
		}
		return normalizeTypeName(typeNode.Content(src))
	default:
		return ""
	}
}

func tsVariableTypeName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return normalizeTypeName(typeNode.Content(src))
}

func tsCallTarget(node *sitter.Node, src []byte) basetypes.ToNode {
	if node == nil {
		return basetypes.ToNode{}
	}
	switch node.Type() {
	case "instantiation_expression":
		if functionNode := node.ChildByFieldName("function"); functionNode != nil {
			return tsCallTarget(functionNode, src)
		}
	case "parenthesized_expression", "non_null_expression":
		if node.NamedChildCount() > 0 {
			return tsCallTarget(node.NamedChild(0), src)
		}
	case "as_expression", "satisfies_expression", "type_assertion":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "type", "type_arguments":
				continue
			default:
				return tsCallTarget(child, src)
			}
		}
	}
	name := strings.TrimSpace(node.Content(src))
	if name == "" {
		return basetypes.ToNode{}
	}
	return basetypes.ToNode{ID: "[" + name + "]", Name: name, IsResolved: true}
}

func tsParamNodeID(name string, pos int, filePath string, line, col int, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: basetypes.ParameterIndexFromZeroBased(pos), FilePath: filePath, StartLine: line, StartCol: col, IsResolved: false})
}

func tsLocalNodeID(name string, line, col int, filePath string, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: filePath, IsResolved: false})
}

func dedupeStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
