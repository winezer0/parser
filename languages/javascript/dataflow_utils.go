package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func jsParamName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "required_parameter", "optional_parameter":
		name := node.ChildByFieldName("pattern")
		if name != nil {
			return strings.TrimSpace(name.Content(src))
		}
	case "identifier":
		return strings.TrimSpace(node.Content(src))
	}
	return ""
}

func jsParamNodeID(name string, pos int, filePath string, line, col int, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: basetypes.ParameterIndexFromZeroBased(pos), FilePath: filePath, StartLine: line, StartCol: col, IsResolved: false})
}

func jsLocalNodeID(name string, line, col int, filePath string, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: filePath, IsResolved: false})
}

func jsIsPatternNode(node *sitter.Node) bool {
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

func jsIsMemberLikeAccess(node *sitter.Node) bool {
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

func jsIsReadableMemberAccess(node *sitter.Node) bool {
	if !jsIsMemberLikeAccess(node) {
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

func jsIsWritableMemberAccess(node *sitter.Node) bool {
	if !jsIsMemberLikeAccess(node) {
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

func jsUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "call_expression":
		return node
	case "parenthesized_expression", "await_expression", "yield_expression":
		if node.NamedChildCount() > 0 {
			return jsUnderlyingCallExpression(node.NamedChild(0))
		}
	case "member_expression", "subscript_expression":
		return jsUnderlyingCallExpression(node.ChildByFieldName("object"))
	}
	return nil
}

// jsReturnCallExpressions returns every call that can supply a return value.
// A conditional return may have more than one call source; preserving all of
// them keeps returns_to directional instead of collapsing the result into a
// generic value_flow edge.
func jsReturnCallExpressions(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "call_expression":
		return []*sitter.Node{node}
	case "parenthesized_expression", "await_expression", "yield_expression":
		if node.NamedChildCount() > 0 {
			return jsReturnCallExpressions(node.NamedChild(0))
		}
	case "member_expression", "subscript_expression":
		return jsReturnCallExpressions(node.ChildByFieldName("object"))
	case "ternary_expression", "conditional_expression":
		var calls []*sitter.Node
		calls = append(calls, jsReturnCallExpressions(node.ChildByFieldName("consequence"))...)
		calls = append(calls, jsReturnCallExpressions(node.ChildByFieldName("alternative"))...)
		return calls
	}
	return nil
}

func jsCallTarget(node *sitter.Node, src []byte) basetypes.ToNode {
	if node == nil {
		return basetypes.ToNode{}
	}
	name := strings.TrimSpace(node.Content(src))
	if name == "" {
		return basetypes.ToNode{}
	}
	return basetypes.ToNode{ID: "[" + name + "]", Name: name, IsResolved: true}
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
