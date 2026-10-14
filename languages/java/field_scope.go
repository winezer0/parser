package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaLocalDeclarationIndex groups direct declarations by lexical AST scope.
func javaLocalDeclarationIndex(root *sitter.Node) map[uintptr][]*sitter.Node {
	index := make(map[uintptr][]*sitter.Node)
	walkJavaNodes(root, func(node *sitter.Node) bool {
		scope := node.Parent()
		switch node.Type() {
		case "local_variable_declaration", "catch_formal_parameter":
		case "resource":
			if scope != nil && scope.Type() == "resource_specification" {
				scope = scope.Parent()
			}
		default:
			return true
		}
		if scope != nil {
			index[scope.Id()] = append(index[scope.Id()], node)
		}
		return true
	})
	return index
}

// javaScopeContainsBinding limits resource names to the resource list and try body.
func javaScopeContainsBinding(scope, access *sitter.Node) bool {
	if scope.Type() != "try_with_resources_statement" {
		return true
	}
	for _, field := range []string{"resources", "body"} {
		part := scope.ChildByFieldName(field)
		if part != nil && part.StartByte() <= access.StartByte() && access.StartByte() < part.EndByte() {
			return true
		}
	}
	return false
}

// javaScopedLocalType finds the nearest declaration visible at one AST access site.
func javaScopedLocalType(access *sitter.Node, receiver string, src []byte, declarations map[uintptr][]*sitter.Node) (string, bool) {
	if access == nil {
		return "", false
	}
	for parent := access.Parent(); parent != nil; parent = parent.Parent() {
		if isJavaFunctionDeclaration(parent) {
			return "", false
		}
		if parent.Type() == "lambda_expression" {
			if typeName, found := javaLambdaParameterType(parent, receiver, src); found {
				return typeName, true
			}
		}
		if typeName, found := javaLoopBindingType(parent, receiver, access.StartByte(), src); found {
			return typeName, true
		}
		if parent.Type() == "local_variable_declaration" {
			if typeName, found := javaDeclaredLocalType(parent, receiver, access.StartByte(), src); found {
				return typeName, true
			}
		}
		if parent.Type() != "block" && parent.Type() != "switch_block" && parent.Type() != "for_statement" && parent.Type() != "catch_clause" && parent.Type() != "try_with_resources_statement" {
			continue
		}
		if !javaScopeContainsBinding(parent, access) {
			continue
		}
		bindings := declarations[parent.Id()]
		for i := len(bindings) - 1; i >= 0; i-- {
			declaration := bindings[i]
			if declaration.StartByte() >= access.StartByte() {
				continue
			}
			if typeName, found := javaDeclaredLocalType(declaration, receiver, access.StartByte(), src); found {
				return typeName, true
			}
		}
	}
	return "", false
}

// javaLoopBindingType limits loop variables to their own loop's body and expressions.
func javaLoopBindingType(loop *sitter.Node, receiver string, before uint32, src []byte) (string, bool) {
	switch loop.Type() {
	case "enhanced_for_statement":
		body := loop.ChildByFieldName("body")
		name := loop.ChildByFieldName("name")
		typeNode := loop.ChildByFieldName("type")
		if body != nil && name != nil && typeNode != nil && body.StartByte() <= before && strings.TrimSpace(name.Content(src)) == receiver {
			return normalizeJavaTypeName(typeNode.Content(src)), true
		}
	}
	return "", false
}

// javaLexicalDeclaration finds a direct local, catch parameter, or resource declaration.
func javaLexicalDeclaration(declaration *sitter.Node, receiver string, before uint32, src []byte) (*sitter.Node, string, bool) {
	if declaration == nil {
		return nil, "", false
	}
	if declaration.Type() == "local_variable_declaration" {
		for i := int(declaration.NamedChildCount()) - 1; i >= 0; i-- {
			child := declaration.NamedChild(i)
			if child != nil && child.Type() == "variable_declarator" {
				if site, typeName, found := javaNamedLexicalDeclaration(declaration, child, receiver, before, src); found {
					return site, typeName, true
				}
			}
		}
		return nil, "", false
	}
	if declaration.Type() == "resource" || declaration.Type() == "catch_formal_parameter" {
		return javaNamedLexicalDeclaration(declaration, declaration, receiver, before, src)
	}
	return nil, "", false
}

// javaNamedLexicalDeclaration returns the source site and type of a matching name.
func javaNamedLexicalDeclaration(declaration, item *sitter.Node, receiver string, before uint32, src []byte) (*sitter.Node, string, bool) {
	name := item.ChildByFieldName("name")
	if name == nil || name.StartByte() >= before || strings.TrimSpace(name.Content(src)) != receiver {
		return nil, "", false
	}
	typeNode := declaration.ChildByFieldName("type")
	if typeNode == nil && declaration.Type() == "catch_formal_parameter" {
		typeNode = declaration.NamedChild(0)
	}
	if typeNode == nil {
		if declaration.Type() == "local_variable_declaration" {
			return item, "", true
		}
		return name, "", true
	}
	rawType := typeNode.Content(src)
	if strings.Contains(rawType, "|") {
		return name, "", true
	}
	typeName := normalizeJavaTypeName(rawType)
	if strings.TrimSpace(rawType) == "var" {
		typeName = inferTypeFromJavaNewExpr(item.ChildByFieldName("value"), src)
	}
	if declaration.Type() == "local_variable_declaration" {
		return item, typeName, true
	}
	return name, typeName, true
}

// javaDeclaredLocalType reads a visible lexical declaration's type.
func javaDeclaredLocalType(declaration *sitter.Node, receiver string, before uint32, src []byte) (string, bool) {
	_, typeName, found := javaLexicalDeclaration(declaration, receiver, before, src)
	return typeName, found
}

// javaScopedParameterType resolves the nearest method or lambda parameter, including captures.
func javaScopedParameterType(access *sitter.Node, receiver string, src []byte, owners map[uintptr]string, result *basetypes.ExtractionResult) (string, bool) {
	for parent := access.Parent(); parent != nil; parent = parent.Parent() {
		if !isJavaFunctionDeclaration(parent) {
			continue
		}
		if result != nil && result.FileFactIndex != nil {
			for _, param := range result.FileFactIndex.Params(owners[parent.Id()], receiver) {
				rawType, _ := param.Meta[basetypes.MetaType].(string)
				return normalizeJavaTypeName(rawType), true
			}
		}
		return "", false
	}
	return "", false
}

// javaLambdaParameterType checks whether a lambda parameter shadows a captured name.
func javaLambdaParameterType(lambda *sitter.Node, receiver string, src []byte) (string, bool) {
	params := lambda.ChildByFieldName("parameters")
	if params == nil {
		return "", false
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		name := param.ChildByFieldName("name")
		if name == nil && param.Type() == "identifier" {
			name = param
		}
		if name == nil || strings.TrimSpace(name.Content(src)) != receiver {
			continue
		}
		typeNode := param.ChildByFieldName("type")
		if typeNode == nil {
			return "", true
		}
		return normalizeJavaTypeName(typeNode.Content(src)), true
	}
	return "", false
}

// javaEnclosingFieldType resolves a field declared by the nearest class.
func javaEnclosingFieldType(access *sitter.Node, receiver string, src []byte) string {
	for parent := access.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() != "class_declaration" {
			continue
		}
		return javaClassFieldType(parent, receiver, src)
	}
	return ""
}

// javaClassFieldType reads only fields declared by the exact enclosing class AST.
func javaClassFieldType(classNode *sitter.Node, receiver string, src []byte) string {
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return ""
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
			if name != nil && strings.TrimSpace(name.Content(src)) == receiver {
				if typeNode := decl.ChildByFieldName("type"); typeNode != nil {
					return normalizeJavaTypeName(typeNode.Content(src))
				}
				return ""
			}
		}
	}
	return ""
}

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
		root := classNode
		for root.Parent() != nil {
			root = root.Parent()
		}
		seen := map[uintptr]bool{classNode.Id(): true}
		for depth := 0; depth < javaMaxLocalInheritanceDepth; depth++ {
			parentName := extractJavaParentClass(classNode, src)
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
	return "", false
}

// javaUniqueRootClass finds one top-level class with the requested name.
func javaUniqueRootClass(root *sitter.Node, name string, src []byte) *sitter.Node {
	var found *sitter.Node
	for i := 0; i < int(root.NamedChildCount()); i++ {
		candidate := root.NamedChild(i)
		if candidate == nil || candidate.Type() != "class_declaration" || javaIdentifierName(candidate, src) != name {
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
			return extractJavaParentClass(node, src)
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
			line := int(decl.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column)
			for _, node := range result.Nodes {
				if node != nil && node.Name == field && node.StartLine == line && node.StartCol == col && (node.Kind == basetypes.KindField || node.Kind == basetypes.KindConstant) {
					return node.ID, true
				}
			}
			return "", true
		}
	}
	return "", false
}
