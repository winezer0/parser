package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// children visits named syntax children in their declaration environment.
func (b *builder) children(node *tsitter.Node, env environment) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.walk(node.NamedChild(i), env)
	}
}

// walk separates declaration syntax from nested evaluation environments.
func (b *builder) walk(node *tsitter.Node, env environment) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "function_declaration", "anonymous_function", "getter", "setter", "secondary_constructor":
		b.function(node, env)
	case "class_declaration", "object_declaration", "companion_object", "object_literal":
		b.class(node, env)
	case "lambda_literal":
		b.lambda(node, env)
	case "for_statement", "catch_block", "when_expression":
		b.control(node, env)
	case "property_declaration":
		b.property(node, env)
	case "type_alias":
		b.bind(child(node, "type_identifier"), env, basetypes.LexicalType, b.visibility(node, env))
	case "statements", "control_structure_body":
		scope := b.AddScope(env.scope, basetypes.LexicalBlock, position(node, false), position(node, true))
		b.children(node, environment{scope: scope, ordered: true})
	case "import_list", "import_header", "package_header", "type_parameters", "user_type", "function_type", "nullable_type":
		return
	default:
		b.children(node, env)
	}
}

// declarationScope places ordinary file declarations below explicit import lookup.
func (b *builder) declarationScope(env environment) int {
	if env.memberScope != 0 {
		return env.memberScope
	}
	if env.scope == b.importScope {
		return b.packageScope
	}
	return env.scope
}

// bind retains the identities of same-scope callable overloads without choosing a target.
func (b *builder) bind(name *tsitter.Node, env environment, kind string, visible basetypes.LexicalPosition) int {
	if name == nil || name.Content(b.source) == "_" {
		return -1
	}
	scope := b.declarationScope(env)
	declaration := position(name, false)
	if previous, exists := b.Binding(scope, name.Content(b.source)); exists {
		binding := &b.Snapshot.Bindings[previous]
		if kind == basetypes.LexicalFunction && binding.Kind == kind {
			binding.AdditionalDeclarations = append(binding.AdditionalDeclarations, declaration)
		} else if binding.Kind != kind {
			binding.Kind = basetypes.LexicalUnknown
			binding.Stable = false
			binding.InitializedAt = nil
		}
		return previous
	}
	return b.AddBinding(basetypes.LexicalBindingFact{Name: name.Content(b.source), ScopeID: scope, Kind: kind, Declaration: declaration, VisibleFrom: visible, InitializedAt: &visible, Stable: kind == basetypes.LexicalFunction || kind == basetypes.LexicalType, Ordered: env.ordered})
}

// visibility returns a declaration's source-order boundary or enclosing declaration-scope start.
func (b *builder) visibility(node *tsitter.Node, env environment) basetypes.LexicalPosition {
	if env.ordered {
		return position(node, true)
	}
	return b.Snapshot.Scopes[b.declarationScope(env)-1].Start
}

// property binds only target identifiers and evaluates initializer expressions separately.
func (b *builder) property(node *tsitter.Node, env environment) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		switch c.Type() {
		case "variable_declaration", "multi_variable_declaration":
			kind := basetypes.LexicalVariable
			if env.memberScope != 0 {
				kind = basetypes.LexicalField
			}
			b.propertyPattern(c, node, env, kind)
		case "modifiers", "binding_pattern_kind", "type_parameters", "type_constraints":
			continue
		default:
			b.walk(c, env)
		}
	}
}

// propertyPattern separates declaration visibility from initializer completion.
func (b *builder) propertyPattern(target, declaration *tsitter.Node, env environment, kind string) {
	first := len(b.Snapshot.Bindings)
	b.pattern(target, env, b.visibility(declaration, env), kind)
	initialized := position(declaration, true)
	literal := child(declaration, kotlinCallableLiteral)
	pattern := child(declaration, kotlinBindingPattern)
	immutableCallable := literal != nil && pattern != nil && pattern.Content(b.source) == kotlinImmutableBinding
	for i := first; i < len(b.Snapshot.Bindings); i++ {
		b.Snapshot.Bindings[i].InitializedAt = &initialized
		if immutableCallable {
			b.Snapshot.Bindings[i].Stable = true
			b.AddEvent(i, basetypes.LexicalBindingEvent{At: initialized, State: basetypes.LexicalBound, CallableDeclaration: position(literal, false)})
		}
	}
}

const (
	kotlinCallableLiteral  = "lambda_literal"
	kotlinBindingPattern   = "binding_pattern_kind"
	kotlinImmutableBinding = "val"
)

// pattern reads Kotlin declaration targets without binding identifiers in their types.
func (b *builder) pattern(node *tsitter.Node, env environment, visible basetypes.LexicalPosition, kind string) {
	if node == nil {
		return
	}
	if node.Type() == "multi_variable_declaration" {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			b.pattern(node.NamedChild(i), env, visible, kind)
		}
		return
	}
	name := child(node, "simple_identifier")
	if slot := b.bind(name, env, kind, visible); slot >= 0 {
		b.Snapshot.Bindings[slot].TypeName = declaredType(node, b.source)
	}
}

// declaredType preserves explicit type syntax independently of name selection.
func declaredType(node *tsitter.Node, source []byte) string {
	if typ := declaredTypeNode(node); typ != nil {
		return typ.Content(source)
	}
	return ""
}

// declaredTypeNode selects the direct declared type without inspecting initializer expressions.
func declaredTypeNode(node *tsitter.Node) *tsitter.Node {
	for _, kind := range []string{"user_type", "nullable_type", "function_type", "parenthesized_type", "not_nullable_type"} {
		if typ := child(node, kind); typ != nil {
			return typ
		}
	}
	return nil
}
