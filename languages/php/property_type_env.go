package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	phpPropertyTypePHPDoc = iota + 1
	phpPropertyTypeAssignment
	phpPropertyTypeDeclared
)

type phpPropertyBinding struct {
	name     string
	typeName string
	priority int
}

type phpPropertyScope struct {
	owner    *sitter.Node
	start    int
	end      int
	bindings []phpPropertyBinding
}

// phpCollectPropertyScopes collects property type evidence for each PHP type container.
func phpCollectPropertyScopes(root *sitter.Node, src []byte, env *phpExpressionContext) {
	if root == nil || env == nil {
		return
	}
	phpWalkPropertyClasses(root, src, env)
}

// phpWalkPropertyClasses visits each PHP container without sharing bindings between classes.
func phpWalkPropertyClasses(node *sitter.Node, src []byte, env *phpExpressionContext) {
	if node == nil {
		return
	}
	if phpIsPropertyContainer(node) {
		env.properties = append(env.properties, phpBuildPropertyScope(node, src, env))
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		phpWalkPropertyClasses(node.NamedChild(i), src, env)
	}
}

// phpIsPropertyContainer reports whether a node can own instance properties.
func phpIsPropertyContainer(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "class_declaration", "anonymous_class", "trait_declaration", "enum_declaration":
		return true
	default:
		return false
	}
}

// phpBuildPropertyScope builds prioritized property bindings for one PHP container.
func phpBuildPropertyScope(node *sitter.Node, src []byte, expressions *phpExpressionContext) phpPropertyScope {
	scope := phpPropertyScope{
		owner: node,
		start: int(node.StartPoint().Row) + 1,
		end:   phpNodeEndLine(node),
	}
	body := phpFindNamedChild(node, "declaration_list")
	if body == nil {
		return scope
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		member := body.NamedChild(i)
		if member == nil {
			continue
		}
		switch member.Type() {
		case "property_declaration":
			phpAddDeclaredPropertyBindings(member, src, &scope)
		case "method_declaration":
			if phpDeclarationMethodName(member, src) == "__construct" {
				phpAddConstructorPropertyBindings(member, expressions, &scope)
			}
		}
	}
	return scope
}

// phpAddDeclaredPropertyBindings adds native or PHPDoc property declarations.
func phpAddDeclaredPropertyBindings(node *sitter.Node, src []byte, scope *phpPropertyScope) {
	rawType, priority := phpPropertyType(node, src)
	typeName := phpNormalizeClassName(rawType)
	if typeName == "" {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		property := node.NamedChild(i)
		if property == nil || property.Type() != "property_element" {
			continue
		}
		name := phpPropertyElementName(property, src)
		phpAddPropertyBinding(scope, name, typeName, priority)
	}
}

// phpAddConstructorPropertyBindings adds promoted and typed-assignment property bindings.
func phpAddConstructorPropertyBindings(node *sitter.Node, expressions *phpExpressionContext, scope *phpPropertyScope) {
	params := node.ChildByFieldName("parameters")
	if params != nil {
		for i := 0; i < int(params.NamedChildCount()); i++ {
			param := params.NamedChild(i)
			if param.Type() != "property_promotion_parameter" {
				continue
			}
			name := findPHPParamName(param)
			annotation := param.ChildByFieldName("type")
			if name != nil && annotation != nil {
				phpAddPropertyBinding(scope, strings.TrimPrefix(name.Content(expressions.source), "$"), phpNormalizeClassName(annotation.Content(expressions.source)), phpPropertyTypeDeclared)
			}
		}
	}
	phpWalkConstructorAssignments(node, expressions.source, expressions, scope, false)
}

// phpWalkConstructorAssignments records assignments from typed parameters or new expressions.
func phpWalkConstructorAssignments(node *sitter.Node, src []byte, expressions *phpExpressionContext, scope *phpPropertyScope, conditional bool) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "if_statement", "else_clause", "else_if_clause", "switch_statement", "match_expression", "try_statement", "catch_clause", "for_statement", "foreach_statement", "while_statement", "do_statement", "conditional_expression":
		conditional = true
	}
	if node.Type() == "assignment_expression" {
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		name := phpThisPropertyName(left, src)
		typeName := phpAssignedPropertyType(right, src, expressions)
		if conditional {
			typeName = ""
		} else if name != "" {
			// A definite later write replaces earlier constructor assignment evidence.
			kept := scope.bindings[:0]
			for _, binding := range scope.bindings {
				if binding.name != name || binding.priority != phpPropertyTypeAssignment {
					kept = append(kept, binding)
				}
			}
			scope.bindings = kept
		}
		phpAddPropertyBinding(scope, name, typeName, phpPropertyTypeAssignment)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && phpIsTypeScope(child) {
			continue
		}
		phpWalkConstructorAssignments(child, src, expressions, scope, conditional)
	}
}

// phpAssignedPropertyType resolves the type assigned to a constructor property.
func phpAssignedPropertyType(node *sitter.Node, src []byte, expressions *phpExpressionContext) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "variable", "variable_name":
		selected := expressions.lookup(strings.TrimSpace(node.Content(src)), "", node)
		if selected.State != basetypes.LexicalBound {
			return ""
		}
		return selected.Binding.TypeName
	case "object_creation_expression":
		return extractPHPNewClassName(node, src)
	default:
		return ""
	}
}

// phpAddPropertyBinding appends a property binding, including unknown assignments.
func phpAddPropertyBinding(scope *phpPropertyScope, name, typeName string, priority int) {
	if scope == nil || name == "" || priority == 0 || (typeName == "" && priority != phpPropertyTypeAssignment) {
		return
	}
	scope.bindings = append(scope.bindings, phpPropertyBinding{
		name: name, typeName: typeName, priority: priority,
	})
}

// lookupProperty returns an unambiguous highest-priority property type in the containing class.
func (env *phpExpressionContext) lookupProperty(name string, line int) string {
	if env == nil || name == "" {
		return ""
	}
	var selected *phpPropertyScope
	for i := range env.properties {
		scope := &env.properties[i]
		if line < scope.start || (scope.end > 0 && line > scope.end) {
			continue
		}
		if selected == nil || scope.start >= selected.start && scope.end <= selected.end {
			selected = scope
		}
	}
	if selected == nil {
		return ""
	}
	typeName, _ := phpResolvePropertyBinding(selected.bindings, name)
	return typeName
}

// lookup returns the strongest unambiguous type for one property scope.
func (scope *phpPropertyScope) lookup(name string) (string, int) {
	if scope == nil {
		return "", 0
	}
	return phpResolvePropertyBinding(scope.bindings, name)
}

// phpResolvePropertyBinding selects the unambiguous highest-priority property binding.
func phpResolvePropertyBinding(bindings []phpPropertyBinding, name string) (string, int) {
	if name == "" {
		return "", 0
	}
	bestPriority := 0
	result := ""
	ambiguous := false
	for _, binding := range bindings {
		if binding.name != name || binding.priority < bestPriority {
			continue
		}
		if binding.priority > bestPriority {
			bestPriority, result, ambiguous = binding.priority, binding.typeName, false
			continue
		}
		if binding.typeName != result {
			ambiguous = true
		}
	}
	if ambiguous {
		return "", 0
	}
	return result, bestPriority
}

// phpThisPropertyName extracts a static property name from a $this member access.
func phpThisPropertyName(node *sitter.Node, src []byte) string {
	if node == nil || (node.Type() != "member_access_expression" && node.Type() != "nullsafe_member_access_expression") {
		return ""
	}
	object := node.ChildByFieldName("object")
	if object == nil || strings.TrimSpace(object.Content(src)) != "$this" {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil || (nameNode.Type() != "name" && nameNode.Type() != "variable_name") {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
}

// phpPropertyElementName extracts a declared PHP property name.
func phpPropertyElementName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
}

// phpDeclarationMethodName extracts a PHP method declaration name.
func phpDeclarationMethodName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return strings.TrimSpace(nameNode.Content(src))
}

// phpFindNamedChild finds the first direct named child with the requested type.
func phpFindNamedChild(node *sitter.Node, nodeType string) *sitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == nodeType {
			return child
		}
	}
	return nil
}

// phpPropertyType returns the strongest declared property type and its priority.
func phpPropertyType(node *sitter.Node, src []byte) (string, int) {
	if node == nil {
		return "", 0
	}
	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
			return typeName, phpPropertyTypeDeclared
		}
	}
	doc := extractPHPDocAbove(src, int(node.StartPoint().Row))
	if doc == "" {
		return "", 0
	}
	typeName := strings.TrimSpace(parsePHPDoc(doc).varType)
	if typeName == "" {
		return "", 0
	}
	return typeName, phpPropertyTypePHPDoc
}
