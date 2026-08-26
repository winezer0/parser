package typescript

import sitter "github.com/winezer0/parser/tsitter"

// tsImportVisibleAtCall reports whether a file import remains the lexical
// binding used by a call receiver. Declarations shadow their whole JavaScript
// scope, including the temporal dead zone before let and const declarations.
func tsImportVisibleAtCall(call *sitter.Node, name string, src []byte) bool {
	if call == nil || name == "" {
		return false
	}
	for child, scope := call, call.Parent(); scope != nil; child, scope = scope, scope.Parent() {
		switch scope.Type() {
		case "statement_block", "program", "switch_body":
			if tsDirectScopeBinds(scope, name, src) {
				return false
			}
		case "catch_clause":
			if tsBindingContains(scope.ChildByFieldName("parameter"), name, src) {
				return false
			}
		case "for_statement", "for_in_statement":
			if tsForScopeBinds(scope, name, src) {
				return false
			}
		}
		if tsFunctionLike(scope) {
			if tsFunctionBinds(scope, name, src) {
				return false
			}
			// The body block was already checked while walking from the call.
			_ = child
		}
	}
	return true
}

func tsFunctionLike(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "function_declaration", "generator_function_declaration", "function_expression",
		"generator_function", "arrow_function", "method_definition":
		return true
	}
	return false
}

func tsFunctionBinds(fn *sitter.Node, name string, src []byte) bool {
	if tsBindingContains(fn.ChildByFieldName("parameters"), name, src) ||
		tsBindingContains(fn.ChildByFieldName("parameter"), name, src) {
		return true
	}
	body := fn.ChildByFieldName("body")
	found := false
	walkTSNodes(body, func(node *sitter.Node) bool {
		if found || (node != body && tsFunctionLike(node)) {
			return false
		}
		if node.Type() == "variable_declaration" && tsDeclarationBinds(node, name, src) {
			found = true
		}
		return !found
	})
	return found
}

func tsDirectScopeBinds(scope *sitter.Node, name string, src []byte) bool {
	for i := 0; i < int(scope.NamedChildCount()); i++ {
		child := scope.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "lexical_declaration", "variable_declaration":
			if tsDeclarationBinds(child, name, src) {
				return true
			}
		case "function_declaration", "generator_function_declaration", "class_declaration":
			if tsBindingContains(child.ChildByFieldName("name"), name, src) {
				return true
			}
		}
	}
	return false
}

func tsForScopeBinds(scope *sitter.Node, name string, src []byte) bool {
	for _, field := range []string{"initializer", "left"} {
		if node := scope.ChildByFieldName(field); node != nil && tsDeclarationBinds(node, name, src) {
			return true
		}
	}
	return false
}

func tsDeclarationBinds(declaration *sitter.Node, name string, src []byte) bool {
	if declaration == nil {
		return false
	}
	if declaration.Type() == "variable_declarator" {
		return tsBindingContains(declaration.ChildByFieldName("name"), name, src)
	}
	for i := 0; i < int(declaration.NamedChildCount()); i++ {
		if tsDeclarationBinds(declaration.NamedChild(i), name, src) {
			return true
		}
	}
	return false
}

func tsBindingContains(pattern *sitter.Node, name string, src []byte) bool {
	if pattern == nil {
		return false
	}
	if pattern.Type() == "identifier" || pattern.Type() == "shorthand_property_identifier_pattern" {
		return pattern.Content(src) == name
	}
	if pattern.Type() == "pair_pattern" {
		return tsBindingContains(pattern.ChildByFieldName("value"), name, src)
	}
	for i := 0; i < int(pattern.NamedChildCount()); i++ {
		if tsBindingContains(pattern.NamedChild(i), name, src) {
			return true
		}
	}
	return false
}
