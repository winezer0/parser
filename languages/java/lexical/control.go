package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// block carries definite pattern bindings across statements after an abrupt branch.
func (b *builder) block(node *tsitter.Node, env environment) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		statement := node.NamedChild(i)
		if statement.Type() != "if_statement" {
			b.visit(statement, env)
			continue
		}
		after := b.conditional(statement, env)
		if len(after) == 0 || i+1 == int(node.NamedChildCount()) {
			continue
		}
		start, end := position(node.NamedChild(i+1), false), position(node, true)
		env = b.flowScope(env, start, end, after)
	}
}

// lambda captures local values at creation, so later assignments cannot initialize captures retroactively.
func (b *builder) lambda(node *tsitter.Node, env environment) {
	own := b.scope(node, env, basetypes.LexicalFunction)
	visible := position(node.ChildByFieldName("body"), false)
	b.parameters(node.ChildByFieldName("parameters"), own, visible)
	b.visit(node.ChildByFieldName("body"), own)
}

// enhancedFor evaluates its iterable outside the target's binding region.
func (b *builder) enhancedFor(node *tsitter.Node, env environment) {
	b.visit(node.ChildByFieldName("value"), env)
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	own := b.scope(body, env, basetypes.LexicalControl)
	raw := ""
	if typ := node.ChildByFieldName("type"); typ != nil {
		raw = typ.Content(b.source)
	}
	b.bind(node.ChildByFieldName("name"), own, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalVariable, typeName: raw, ordered: true})
	b.visit(body, own)
}

// resources limits resource declarations to the specification and try body.
func (b *builder) resources(node *tsitter.Node, env environment) {
	resources, body := node.ChildByFieldName("resources"), node.ChildByFieldName("body")
	if resources == nil || body == nil {
		b.Incomplete("incomplete Java resources")
		return
	}
	own := environment{scope: b.AddScope(env.scope, basetypes.LexicalControl, position(resources, false), position(body, true))}
	for i := 0; i < int(resources.NamedChildCount()); i++ {
		resource := resources.NamedChild(i)
		name, value := resource.ChildByFieldName("name"), resource.ChildByFieldName("value")
		if name != nil {
			at, end := position(name, false), position(resource, true)
			raw := ""
			if typ := resource.ChildByFieldName("type"); typ != nil {
				raw = typ.Content(b.source)
			}
			b.bind(name, own, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalVariable, typeName: raw, visible: &at, initialized: &end, ordered: true})
		}
		b.visit(value, own)
	}
	b.visit(body, own)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		part := node.NamedChild(i)
		if part.Type() == "catch_clause" || part.Type() == "finally_clause" {
			b.visit(part, env)
		}
	}
}

// catch declares the exception parameter only in its catch clause.
func (b *builder) catch(node *tsitter.Node, env environment) {
	own := b.scope(node, env, basetypes.LexicalClause)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		part := node.NamedChild(i)
		if part.Type() != "catch_formal_parameter" {
			b.visit(part, own)
			continue
		}
		raw := ""
		for j := 0; j < int(part.NamedChildCount()); j++ {
			if typ := part.NamedChild(j); typ.Type() == "catch_type" {
				raw = typ.Content(b.source)
			}
		}
		b.bind(part.ChildByFieldName("name"), own, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalParameter, typeName: raw})
	}
}

// creation separates anonymous members from the surrounding local environment.
func (b *builder) creation(node *tsitter.Node, env environment) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		part := node.NamedChild(i)
		if part.Type() != "class_body" {
			b.visit(part, env)
			continue
		}
		own := b.scope(part, env, basetypes.LexicalClass)
		b.Snapshot.Scopes[own.scope-1].Dynamic = true
		own = b.scope(part, own, basetypes.LexicalClass)
		own.member = true
		b.children(part, own)
	}
}

// assignment records direct initialization without assigning a name from another lexical scope.
func (b *builder) assignment(node *tsitter.Node, env environment) {
	b.children(node, env)
	name := node.ChildByFieldName("left")
	if name == nil || name.Type() != "identifier" {
		return
	}
	for id := env.scope; id != 0; id = b.Snapshot.Scopes[id-1].ParentID {
		if index, ok := b.BindingNamespace(id, name.Content(b.source), basetypes.LexicalNamespaceValue); ok {
			fact := &b.Snapshot.Bindings[index]
			if fact.Kind == basetypes.LexicalField || fact.Kind == basetypes.LexicalParameter {
				return
			}
			state := basetypes.LexicalBound
			if conditionalWrite(node) {
				state = basetypes.LexicalUnknown
			}
			b.AddEvent(index, basetypes.LexicalBindingEvent{At: position(node, true), State: state})
			fact.Stable = true
			return
		}
	}
}

// conditionalWrite identifies writes whose execution is not guaranteed at a later join.
func conditionalWrite(node *tsitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "method_declaration", "constructor_declaration", "lambda_expression":
			return false
		case "if_statement", "while_statement", "do_statement", "for_statement", "enhanced_for_statement", "switch_expression", "try_statement", "try_with_resources_statement", "ternary_expression":
			return true
		}
	}
	return false
}
