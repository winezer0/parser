package c_lang

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// cBuildTypeEnv 构建局部变量→类型映射：从函数体内的声明中提取
func cBuildTypeEnv(root *sitter.Node, src []byte, funcRanges []funcRange) map[string]map[string]string {
	if root == nil {
		return nil
	}
	tenv := make(map[string]map[string]string)
	for _, fr := range funcRanges {
		scope := make(map[string]string)
		cCollectLocalVars(root, src, fr.StartLine, fr.EndLine, scope)
		if len(scope) > 0 {
			tenv[fr.ID] = scope
		}
	}
	return tenv
}

// cCollectLocalVars 在指定行范围内收集局部变量声明
func cCollectLocalVars(node *sitter.Node, src []byte, startLine, endLine int, scope map[string]string) {
	if node == nil {
		return
	}
	nodeStart := int(node.StartPoint().Row) + 1
	nodeEnd := int(node.EndPoint().Row) + 1
	if nodeStart > endLine || nodeEnd < startLine {
		return
	}
	if nodeStart >= startLine && nodeEnd <= endLine && node.Type() == "declaration" {
		typeName := cExtractDeclType(node, src)
		if typeName == "" {
			return
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			child := node.NamedChild(index)
			if child == nil {
				continue
			}
			varName := cExtractDeclaratorName(child, src)
			if varName != "" {
				scope[varName] = typeName
			}
		}
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		cCollectLocalVars(node.NamedChild(index), src, startLine, endLine, scope)
	}
}

// cExtractDeclType 提取声明的类型名称
func cExtractDeclType(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "declaration" {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	switch typeNode.Type() {
	case "primitive_type":
		return typeNode.Content(src)
	case "struct_specifier":
		nameNode := typeNode.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(src)
		}
		return ""
	case "union_specifier", "enum_specifier":
		nameNode := typeNode.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(src)
		}
		return ""
	case "type_identifier":
		return typeNode.Content(src)
	case "sized_type_specifier":
		return typeNode.Content(src)
	default:
		return typeNode.Content(src)
	}
}

// cExtractDeclaratorName 从声明器的子节点中提取变量名
func cExtractDeclaratorName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier":
		return node.Content(src)
	case "init_declarator":
		decl := node.ChildByFieldName("declarator")
		if decl != nil {
			return cExtractDeclaratorName(decl, src)
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			child := node.NamedChild(index)
			if child != nil && child.Type() == "identifier" {
				return child.Content(src)
			}
		}
		return ""
	case "pointer_declarator":
		decl := node.ChildByFieldName("declarator")
		if decl != nil {
			return cExtractDeclaratorName(decl, src)
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			child := node.NamedChild(index)
			if child != nil && child.Type() == "identifier" {
				return child.Content(src)
			}
		}
		return ""
	case "array_declarator":
		decl := node.ChildByFieldName("declarator")
		if decl != nil {
			return cExtractDeclaratorName(decl, src)
		}
		return ""
	}
	// 回退：搜索 identifier 子节点
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "identifier" {
			return child.Content(src)
		}
	}
	return ""
}

// cNormalizeTypeName 归一化类型名：去掉 struct/union/enum 前缀
func cNormalizeTypeName(raw string) string {
	raw = strings.TrimSpace(raw)
	for _, prefix := range []string{"struct ", "union ", "enum "} {
		if strings.HasPrefix(raw, prefix) {
			return strings.TrimSpace(raw[len(prefix):])
		}
	}
	return raw
}
