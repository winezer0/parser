package c_lang

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// cBuildTypeEnv builds local variables → type mapping: extracted from the declaration in the function body
func cBuildTypeEnv(root *sitter.Node, src []byte, funcRanges *funcRange) map[string]map[string]string {
	if root == nil || funcRanges == nil {
		return nil
	}
	tenv := make(map[string]map[string]string)
	var collect func(*sitter.Node)
	collect = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "declaration" {
			ownerID := funcRanges.FindEnclosingFunc(int(node.StartPoint().Row) + 1)
			if ownerID != "" {
				scope := tenv[ownerID]
				if scope == nil {
					scope = make(map[string]string)
					tenv[ownerID] = scope
				}
				cAddLocalDeclarations(node, src, scope)
			}
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			collect(node.NamedChild(index))
		}
	}
	collect(root)
	return tenv
}

// cAddLocalDeclarations adds the variables declared by one C declaration node.
func cAddLocalDeclarations(node *sitter.Node, src []byte, scope map[string]string) {
	if node == nil || scope == nil {
		return
	}
	typeName := cExtractDeclType(node, src)
	if typeName == "" {
		return
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		if varName := cExtractDeclaratorName(child, src); varName != "" {
			scope[varName] = typeName
		}
	}
}

// cCollectLocalVars collects local variable declarations within the specified row range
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

// cExtractDeclType extracts the declared type name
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

// cExtractDeclaratorName Extracts the variable name from the declarator's child node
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
	// Fallback: Search identifier child node
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "identifier" {
			return child.Content(src)
		}
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil || child.Type() == "parameter_list" || child.Type() == "type_identifier" {
			continue
		}
		if name := cExtractDeclaratorName(child, src); name != "" {
			return name
		}
	}
	return ""
}

// cNormalizeTypeName normalized type name: remove struct/union/enum prefix
func cNormalizeTypeName(raw string) string {
	raw = strings.TrimSpace(raw)
	for _, prefix := range []string{"struct ", "union ", "enum "} {
		if strings.HasPrefix(raw, prefix) {
			return strings.TrimSpace(raw[len(prefix):])
		}
	}
	return raw
}
