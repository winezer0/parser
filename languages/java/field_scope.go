package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaDirectClassFieldID resolves one field in the exact enclosing class declaration.
func javaDirectClassFieldID(access *sitter.Node, field string, src []byte, result *basetypes.ExtractionResult) (string, bool) {
	if access == nil || result == nil {
		return "", false
	}
	for classNode := access.Parent(); classNode != nil; classNode = classNode.Parent() {
		if classNode.Type() != "class_declaration" {
			continue
		}
		return javaDeclaredClassFieldID(classNode, field, src, result)
	}
	return "", false
}

const javaMaxLocalInheritanceDepth = 16

// javaInheritedClassFieldID resolves the nearest accessible same-file ancestor field.
func javaInheritedClassFieldID(access *sitter.Node, field string, src []byte, result *basetypes.ExtractionResult) (string, bool) {
	if access == nil || result == nil {
		return "", false
	}
	for classNode := access.Parent(); classNode != nil; classNode = classNode.Parent() {
		if classNode.Type() != "class_declaration" {
			continue
		}
		return javaAncestorClassFieldID(classNode, field, src, result)
	}
	return "", false
}

// javaUniqueRootClass finds one top-level class with the requested name.
func javaUniqueRootClass(root *sitter.Node, name string, src []byte) *sitter.Node {
	var found *sitter.Node
	for i := 0; i < int(root.NamedChildCount()); i++ {
		candidate := root.NamedChild(i)
		if candidate == nil || candidate.Type() != "class_declaration" || javasyntax.IdentifierName(candidate, src) != name {
			continue
		}
		if found != nil {
			return nil
		}
		found = candidate
	}
	return found
}

// javaPrivateFieldID reports whether a selected declaration is inaccessible to a subclass.
func javaPrivateFieldID(result *basetypes.ExtractionResult, id string) bool {
	for _, node := range result.Nodes {
		if node != nil && node.ID == id {
			return node.Meta[basetypes.MetaVisibility] == basetypes.VisibilityPrivate
		}
	}
	return false
}

// javaEnclosingSuperclass returns direct superclass syntax for one access site.
func javaEnclosingSuperclass(access *sitter.Node, src []byte) string {
	if access == nil {
		return ""
	}
	for node := access.Parent(); node != nil; node = node.Parent() {
		if node.Type() == "class_declaration" {
			return javasyntax.ParentClass(node, src)
		}
	}
	return ""
}

// javaDeclaredClassFieldID resolves a field declaration in one exact class AST node.
func javaDeclaredClassFieldID(classNode *sitter.Node, field string, src []byte, result *basetypes.ExtractionResult) (string, bool) {
	if classNode == nil {
		return "", false
	}
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return "", false
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		decl := body.NamedChild(i)
		if decl == nil || decl.Type() != "field_declaration" {
			continue
		}
		for j := 0; j < int(decl.NamedChildCount()); j++ {
			item := decl.NamedChild(j)
			if item == nil || item.Type() != "variable_declarator" {
				continue
			}
			name := item.ChildByFieldName("name")
			if name == nil || strings.TrimSpace(name.Content(src)) != field {
				continue
			}
			return javaEmittedFieldID(decl, field, result), true
		}
	}
	return "", false
}

// javaAncestorClassFieldID follows same-file superclass declarations with cycle protection.
func javaAncestorClassFieldID(classNode *sitter.Node, field string, src []byte, result *basetypes.ExtractionResult) (string, bool) {
	root := classNode
	for root.Parent() != nil {
		root = root.Parent()
	}
	seen := map[uintptr]bool{classNode.Id(): true}
	for depth := 0; depth < javaMaxLocalInheritanceDepth; depth++ {
		parentName := javasyntax.ParentClass(classNode, src)
		if parentName == "" || strings.Contains(parentName, ".") {
			return "", false
		}
		parentClass := javaUniqueRootClass(root, parentName, src)
		if parentClass == nil || seen[parentClass.Id()] {
			return "", false
		}
		seen[parentClass.Id()] = true
		id, found := javaDeclaredClassFieldID(parentClass, field, src, result)
		if found {
			if javaPrivateFieldID(result, id) {
				return "", false
			}
			return id, true
		}
		classNode = parentClass
	}
	return "", false
}

// javaEmittedFieldID correlates a selected class field with its existing declaration span.
func javaEmittedFieldID(decl *sitter.Node, field string, result *basetypes.ExtractionResult) string {
	line := basetypes.SourceLineFromTreeSitterRow(decl.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column)
	for _, node := range result.Nodes {
		if node != nil && node.Name == field && node.StartLine == line && node.StartCol == col && (node.Kind == basetypes.KindField || node.Kind == basetypes.KindConstant) {
			return node.ID
		}
	}
	return ""
}
