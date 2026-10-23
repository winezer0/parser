package jsts

import sitter "github.com/winezer0/parser/tsitter"

// BindingIdentifiers returns runtime-bound identifiers without property keys or type names.
func BindingIdentifiers(pattern *sitter.Node) []*sitter.Node {
	var names []*sitter.Node
	for _, target := range patternTargets(pattern) {
		if target.Type() == "identifier" || target.Type() == "shorthand_property_identifier_pattern" {
			names = append(names, target)
		}
	}
	return names
}

// patternTargets selects write references while excluding computed keys, types and default values.
func patternTargets(pattern *sitter.Node) []*sitter.Node {
	if pattern == nil {
		return nil
	}
	switch pattern.Type() {
	case "identifier", "shorthand_property_identifier_pattern", "member_expression", "subscript_expression":
		return []*sitter.Node{pattern}
	case "pair_pattern":
		return patternTargets(pattern.ChildByFieldName("value"))
	case "assignment_pattern", "object_assignment_pattern":
		return patternTargets(pattern.ChildByFieldName("left"))
	case "required_parameter", "optional_parameter":
		if named := pattern.ChildByFieldName("pattern"); named != nil {
			return patternTargets(named)
		}
		return patternTargets(pattern.ChildByFieldName("name"))
	case "rest_pattern", "parenthesized_expression", "non_null_expression", "as_expression", "satisfies_expression", "type_assertion":
		if pattern.NamedChildCount() > 0 {
			if pattern.Type() == "type_assertion" {
				return patternTargets(pattern.NamedChild(int(pattern.NamedChildCount()) - 1))
			}
			return patternTargets(pattern.NamedChild(0))
		}
	case "object_pattern", "array_pattern", "formal_parameters":
		var names []*sitter.Node
		lexicalChildren(pattern, func(child *sitter.Node) { names = append(names, patternTargets(child)...) })
		return names
	}
	return nil
}

// CallableSyntax reports JavaScript/TypeScript value callables that own parameter environments.
func CallableSyntax(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "function_declaration", "generator_function_declaration", "function_expression", "generator_function", "arrow_function", "method_definition":
		return true
	default:
		return false
	}
}

// CallableOwnsEvaluation excludes computed names evaluated outside method parameter environments.
func CallableOwnsEvaluation(callable, use *sitter.Node) bool {
	if !CallableSyntax(callable) || use == nil {
		return false
	}
	if callable.Type() == "method_definition" {
		parameters := callable.ChildByFieldName("parameters")
		if parameters != nil && use.StartByte() < parameters.StartByte() {
			return false
		}
	}
	return true
}

// lexicalChildren visits direct named children without creating a second traversal index.
func lexicalChildren(node *sitter.Node, visit func(*sitter.Node)) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		visit(node.NamedChild(i))
	}
}
