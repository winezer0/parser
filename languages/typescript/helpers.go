package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- 辅助函数 ---

// normalizeTypeName 规范化类型名称
func normalizeTypeName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, ": ")
	s = strings.TrimPrefix(s, "readonly ")
	if i := strings.Index(s, "["); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "Array<")
	s = strings.TrimSuffix(s, ">")
	return strings.TrimSpace(s)
}

// findEnclosingTSContainer 查找最近的外层容器（类/接口）
func findEnclosingTSContainer(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	current := node.Parent()
	for current != nil {
		switch current.Type() {
		case "class_declaration", "interface_declaration":
			nameNode := current.ChildByFieldName("name")
			if nameNode != nil {
				return nameNode.Content(src)
			}
		}
		current = current.Parent()
	}
	return ""
}

// findTSTypeNodeInAST 从 AST 根节点查找指定名称的 class/interface 定义节点。
// 返回节点指针、起始行（0基）、起始列（0基）、节点种类（KindType/KindInterface）。
func findTSTypeNodeInAST(root *sitter.Node, name string, src []byte) (*sitter.Node, int, int, basetypes.NodeKind) {
	if root == nil || name == "" {
		return nil, 0, 0, ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil {
			continue
		}
		var nameNode *sitter.Node
		var kind basetypes.NodeKind
		switch child.Type() {
		case "class_declaration", "type_alias_declaration":
			nameNode = child.ChildByFieldName("name")
			kind = basetypes.KindType
		case "interface_declaration":
			nameNode = child.ChildByFieldName("name")
			kind = basetypes.KindInterface
		default:
			continue
		}
		if nameNode != nil && nameNode.Content(src) == name {
			return child, int(child.StartPoint().Row), int(child.StartPoint().Column), kind
		}
	}
	return nil, 0, 0, ""
}

// funcRange 函数行范围，使用 langutils.FuncRange 统一实现
type funcRange = langutils.FuncRange

// buildFuncRanges 构建函数行范围列表，委托给 langutils
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	return langutils.BuildFuncRanges(result)
}

// findEnclosingFunc 查找包含给定行号的函数，委托给 langutils
func findEnclosingFunc(ranges []funcRange, line int) string {
	return langutils.FindEnclosingFunc(ranges, line)
}

// isTSNodeDefined 检查节点是否已定义
func isTSNodeDefined(result *basetypes.ExtractionResult, nodeID string) bool {
	for _, node := range result.Nodes {
		if node.ID == nodeID {
			return true
		}
	}
	return false
}

// extractTSInterfaceMethods 提取接口方法列表
func extractTSInterfaceMethods(ifaceNode *sitter.Node, src []byte) []string {
	var methods []string
	var body *sitter.Node
	for i := 0; i < int(ifaceNode.NamedChildCount()); i++ {
		child := ifaceNode.NamedChild(i)
		if child.Type() == "interface_body" || child.Type() == "object_type" {
			body = child
			break
		}
	}
	if body == nil {
		return methods
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		switch child.Type() {
		case "method_signature", "property_signature":
			for j := 0; j < int(child.NamedChildCount()); j++ {
				nameNode := child.NamedChild(j)
				if nameNode.Type() == "property_identifier" {
					methods = append(methods, nameNode.Content(src))
					break
				}
			}
		}
	}
	return methods
}

// tsExtractVisibility 提取方法/属性的可见性修饰符（public/private/protected）
// 对于 public_field_definition 节点，先检查 accessibility_modifier 子节点
// 无修饰符时 TypeScript 类字段默认为 public
func tsExtractVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		if child.Type() == "accessibility_modifier" {
			return child.Content(src)
		}
	}
	// public_field_definition 无 accessibility_modifier 时默认为 public
	if node.Type() == "public_field_definition" {
		return basetypes.VisibilityPublic
	}
	return ""
}

func tsIsStaticMember(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		if child.Type() == "static" || strings.TrimSpace(child.Content(src)) == "static" {
			return true
		}
	}
	return strings.HasPrefix(strings.TrimSpace(node.Content(src)), "static ")
}
