package typescript

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// tsImportVisibleAtCall reports whether a file import remains the lexical
// binding used by a call receiver. Declarations shadow their whole JavaScript
// scope, including the temporal dead zone before let and const declarations.
func tsImportVisibleAtCall(call *sitter.Node, name string, src []byte) bool {
	if call == nil || name == "" {
		return false
	}
	for scope := call.Parent(); scope != nil; scope = scope.Parent() {
		switch scope.Type() {
		case "class", "class_declaration":
			if className := scope.ChildByFieldName("name"); className != nil && className.Content(src) == name {
				return false
			}
		case "statement_block", "program", "switch_body":
			if tsDirectScopeBinds(scope, name, src) {
				return false
			}
		case "catch_clause":
			if tsBindingContains(scope.ChildByFieldName("parameter"), name, src) {
				return false
			}
		case "for_statement", "for_in_statement", "for_of_statement":
			if tsForScopeBinds(scope, name, src) {
				return false
			}
		}
		if tsFunctionLike(scope) {
			if tsFunctionBinds(scope, name, src) {
				return false
			}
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
	if (fn.Type() == "function_expression" || fn.Type() == "generator_function") &&
		tsBindingContains(fn.ChildByFieldName("name"), name, src) {
		return true
	}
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

// tsConstructorParamShadows reports a callable parameter hiding a class name.
func tsConstructorParamShadows(node *sitter.Node, name string, src []byte) bool {
	for scope := node.Parent(); scope != nil; scope = scope.Parent() {
		if tsFunctionLike(scope) && (tsBindingContains(scope.ChildByFieldName("parameters"), name, src) || tsBindingContains(scope.ChildByFieldName("parameter"), name, src)) {
			return true
		}
	}
	return false
}

func tsDirectScopeBinds(scope *sitter.Node, name string, src []byte) bool {
	if scope.Type() == "switch_body" && tsDirectLexicalScopeBinds(scope, name, src) {
		return true
	}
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
		case "class_declaration":
			if className := child.ChildByFieldName("name"); className != nil && className.Content(src) == name {
				return true
			}
		case "function_declaration", "generator_function_declaration":
			if tsBindingContains(child.ChildByFieldName("name"), name, src) {
				return true
			}
		}
	}
	return false
}

func tsForScopeBinds(scope *sitter.Node, name string, src []byte) bool {
	for _, field := range []string{"initializer", "left"} {
		if node := scope.ChildByFieldName(field); node != nil {
			if tsDeclarationBinds(node, name, src) || (field == "left" && tsBindingContains(node, name, src)) {
				return true
			}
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
	if pattern.Type() == "required_parameter" || pattern.Type() == "optional_parameter" {
		return tsBindingContains(pattern.ChildByFieldName("pattern"), name, src)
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

// tsReceiverMayBeReassigned conservatively demotes a declared type after a write.
func tsReceiverMayBeReassigned(call *sitter.Node, name string, src []byte) bool {
	if call == nil {
		return false
	}
	innermost := true
	for fn := call.Parent(); fn != nil; fn = fn.Parent() {
		if !tsFunctionLike(fn) {
			continue
		}
		body := fn.ChildByFieldName("body")
		limit := fn.EndByte()
		if innermost {
			limit = call.StartByte()
		}
		changed := false
		walkTSNodes(body, func(node *sitter.Node) bool {
			if changed || node.StartByte() >= limit || (node != body && tsFunctionLike(node) && !tsImmediatelyInvokedCallable(node, name, src, limit)) {
				return false
			}
			if node.Type() == "assignment_expression" || node.Type() == "augmented_assignment_expression" {
				left := node.ChildByFieldName("left")
				if left != nil && (left.Type() == "identifier" || left.Type() == "member_expression") && left.Content(src) == name &&
					(left.Type() != "identifier" || !tsWriteTargetsShadowedBinding(node, call, body, name, src)) {
					changed = true
					return false
				}
			}
			return true
		})
		if changed {
			return true
		}
		if tsFunctionBinds(fn, name, src) || (body != nil && tsDirectScopeBinds(body, name, src)) {
			return false
		}
		innermost = false
	}
	return false
}

// tsImmediatelyInvokedCallable permits writes from a completed IIFE to affect its caller.
func tsImmediatelyInvokedCallable(node *sitter.Node, name string, src []byte, limit uint32) bool {
	if tsFunctionBinds(node, name, src) {
		return false
	}
	parent := node.Parent()
	for parent != nil && parent.Type() == "parenthesized_expression" {
		parent = parent.Parent()
	}
	if parent != nil && parent.Type() == "call_expression" && parent.EndByte() <= limit {
		function := parent.ChildByFieldName("function")
		if function != nil && function.StartByte() <= node.StartByte() && function.EndByte() >= node.EndByte() {
			return true
		}
	}
	return tsDirectLocalClosureCalled(node, src, limit)
}

// tsDirectLocalClosureCalled recognizes a const closure invoked in its own block.
func tsDirectLocalClosureCalled(node *sitter.Node, src []byte, limit uint32) bool {
	declarator := node.Parent()
	if declarator == nil || declarator.Type() != "variable_declarator" {
		return false
	}
	value := declarator.ChildByFieldName("value")
	name := declarator.ChildByFieldName("name")
	if value == nil || !value.Equal(node) || name == nil || name.Type() != "identifier" {
		return false
	}
	declaration := declarator.Parent()
	if declaration == nil || declaration.Type() != "lexical_declaration" || !strings.HasPrefix(strings.TrimSpace(declaration.Content(src)), "const ") {
		return false
	}
	scope := declaration.Parent()
	if scope == nil || scope.Type() != "statement_block" {
		return false
	}
	aliases := tsConstClosureAliases(scope, name.Content(src), node.EndByte(), limit, src)
	called := false
	walkTSNodes(scope, func(call *sitter.Node) bool {
		if called || call.StartByte() >= limit || (call != scope && tsFunctionLike(call)) {
			return false
		}
		if call.Type() != "call_expression" || call.StartByte() < declaration.EndByte() || call.EndByte() > limit {
			return true
		}
		function := call.ChildByFieldName("function")
		if function != nil && function.Type() == "identifier" && tsNestedClosureAliasCall(call, scope, aliases, src) {
			called = true
			return false
		}
		if function != nil && function.Type() == "identifier" && aliases[function.Content(src)] > 0 && aliases[function.Content(src)] <= call.StartByte() &&
			!tsAliasWrittenBefore(scope, function.Content(src), aliases[function.Content(src)], call.StartByte(), src) &&
			!tsWriteTargetsShadowedBinding(call, node, scope, function.Content(src), src) {
			called = true
			return false
		}
		return true
	})
	return called
}

// tsNestedClosureAliasCall follows lexical aliases without crossing shadowed bindings.
func tsNestedClosureAliasCall(call, outer *sitter.Node, aliases map[string]uint32, src []byte) bool {
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != "identifier" {
		return false
	}
	return tsNestedClosureAlias(function.Content(src), call.Parent(), call.StartByte(), outer, aliases, src)
}

// tsNestedClosureAlias resolves each initializer at its declaration site.
func tsNestedClosureAlias(name string, scope *sitter.Node, at uint32, outer *sitter.Node, aliases map[string]uint32, src []byte) bool {
	for block := scope; block != nil && !block.Equal(outer); block = block.Parent() {
		switch block.Type() {
		case "catch_clause":
			if tsBindingContains(block.ChildByFieldName("parameter"), name, src) {
				return false
			}
		case "for_statement", "for_in_statement", "for_of_statement":
			if tsForScopeBinds(block, name, src) {
				return false
			}
		}
		if block.Type() != "statement_block" {
			continue
		}
		for i := 0; i < int(block.NamedChildCount()); i++ {
			declaration := block.NamedChild(i)
			if declaration == nil || declaration.StartByte() >= at || declaration.Type() != "lexical_declaration" {
				continue
			}
			text := strings.TrimSpace(declaration.Content(src))
			if !strings.HasPrefix(text, "const ") && !strings.HasPrefix(text, "let ") {
				continue
			}
			for j := 0; j < int(declaration.NamedChildCount()); j++ {
				binding := declaration.NamedChild(j)
				if binding == nil || binding.Type() != "variable_declarator" {
					continue
				}
				id := binding.ChildByFieldName("name")
				value := binding.ChildByFieldName("value")
				if id == nil || id.Type() != "identifier" || id.Content(src) != name {
					continue
				}
				return binding.EndByte() <= at && value != nil && value.Type() == "identifier" &&
					!tsAliasWrittenBefore(block, name, binding.EndByte(), at, src) &&
					tsNestedClosureAlias(value.Content(src), block, binding.StartByte(), outer, aliases, src)
			}
		}
		if tsDirectScopeBinds(block, name, src) {
			return false
		}
	}
	return aliases[name] > 0 && aliases[name] <= at && !tsAliasWrittenBefore(outer, name, aliases[name], at, src)
}

// tsConstClosureAliases follows immutable, same-block aliases to a local closure.
func tsConstClosureAliases(scope *sitter.Node, original string, after, limit uint32, src []byte) map[string]uint32 {
	aliases := map[string]uint32{original: after}
	for i := 0; i < int(scope.NamedChildCount()); i++ {
		declaration := scope.NamedChild(i)
		if declaration == nil || declaration.Type() != "lexical_declaration" || declaration.StartByte() < after || declaration.EndByte() > limit {
			continue
		}
		text := strings.TrimSpace(declaration.Content(src))
		if !strings.HasPrefix(text, "const ") && !strings.HasPrefix(text, "let ") {
			continue
		}
		for j := 0; j < int(declaration.NamedChildCount()); j++ {
			binding := declaration.NamedChild(j)
			if binding == nil || binding.Type() != "variable_declarator" {
				continue
			}
			name := binding.ChildByFieldName("name")
			value := binding.ChildByFieldName("value")
			if name != nil && name.Type() == "identifier" && value != nil && value.Type() == "identifier" && aliases[value.Content(src)] > 0 && aliases[value.Content(src)] <= binding.StartByte() &&
				!tsAliasWrittenBefore(scope, value.Content(src), aliases[value.Content(src)], binding.StartByte(), src) {
				aliases[name.Content(src)] = binding.EndByte()
			}
		}
	}
	return aliases
}

// tsAliasWrittenBefore rejects a mutable alias once its binding may have changed.
func tsAliasWrittenBefore(scope *sitter.Node, name string, after, before uint32, src []byte) bool {
	written := false
	walkTSNodes(scope, func(node *sitter.Node) bool {
		if written || node.StartByte() >= before {
			return false
		}
		if node.EndByte() <= after {
			return false
		}
		switch node.Type() {
		case "assignment_expression", "augmented_assignment_expression":
			if left := node.ChildByFieldName("left"); left != nil && left.Type() == "identifier" && left.Content(src) == name {
				written = true
			}
		case "update_expression":
			if arg := node.ChildByFieldName("argument"); arg != nil && arg.Type() == "identifier" && arg.Content(src) == name {
				written = true
			}
		}
		return !written
	})
	return written
}

// tsWriteTargetsShadowedBinding excludes writes to a block-local name invisible at the access.
func tsWriteTargetsShadowedBinding(write, access, body *sitter.Node, name string, src []byte) bool {
	for scope := write.Parent(); scope != nil && scope != body; scope = scope.Parent() {
		binds := false
		switch scope.Type() {
		case "statement_block", "switch_body":
			binds = tsDirectLexicalScopeBinds(scope, name, src)
		case "catch_clause":
			binds = tsBindingContains(scope.ChildByFieldName("parameter"), name, src)
		case "for_statement", "for_in_statement", "for_of_statement":
			binds = tsForScopeBinds(scope, name, src)
		}
		if binds && (access.StartByte() < scope.StartByte() || access.StartByte() >= scope.EndByte()) {
			return true
		}
	}
	return false
}
