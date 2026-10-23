package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// function introduces parameter lookup independently of statement-scope body declarations.
func (b *builder) function(node *tsitter.Node, env environment) {
	name := child(node, "simple_identifier")
	visible := b.visibility(node, env)
	if env.ordered && name != nil {
		visible = position(name, true)
	}
	b.bind(name, env, basetypes.LexicalFunction, visible)
	parent := env.scope
	if hasReceiverDeclaration(node) {
		parent = b.receiverBoundary(node, parent)
		if env.memberScope != 0 {
			lookup := env.memberScope
			b.Snapshot.Scopes[parent-1].LookupParentID = &lookup
		}
	}
	scope := b.AddScope(parent, basetypes.LexicalFunction, position(node, false), position(node, true))
	b.Snapshot.Scopes[scope-1].Deferred = true
	if env.memberScope != 0 && parent == env.scope {
		lookup := env.memberScope
		b.Snapshot.Scopes[scope-1].LookupParentID = &lookup
	}
	parameters := environment{scope: scope}
	b.typeParameters(node, parameters)
	if list := child(node, "function_value_parameters"); list != nil {
		b.parameters(list, parameters)
	}
	if node.Type() == "setter" {
		b.setterParameter(node, parameters)
	}
	if body := child(node, "function_body"); body != nil {
		b.children(body, environment{scope: scope, ordered: true})
	} else if body := child(node, "statements"); body != nil {
		b.walk(body, environment{scope: scope, ordered: true})
	}
	if delegation := child(node, "constructor_delegation_call"); delegation != nil {
		b.walk(delegation, parameters)
	}
}

// parameters records explicit parameter names and visits their default expressions.
func (b *builder) parameters(list *tsitter.Node, env environment) {
	for i := 0; i < int(list.NamedChildCount()); i++ {
		parameter := list.NamedChild(i)
		if parameter.Type() != "parameter" {
			continue
		}
		name := child(parameter, "simple_identifier")
		visible := b.Snapshot.Scopes[env.scope-1].Start
		if slot := b.bind(name, env, basetypes.LexicalParameter, visible); slot >= 0 {
			initialized := position(parameter, true)
			if value := b.defaultValue(parameter); value != nil {
				initialized = position(value, true)
			}
			b.Snapshot.Bindings[slot].InitializedAt = &initialized
			b.Snapshot.Bindings[slot].TypeName = declaredType(parameter, b.source)
		}
	}
	for i := 0; i < int(list.NamedChildCount()); i++ {
		parameter := list.NamedChild(i)
		if parameter.Type() != "parameter" && parameter.Type() != "parameter_modifiers" {
			b.walk(parameter, env)
		}
	}
}

// setterParameter records an explicit setter name or its genuine implicit value parameter.
func (b *builder) setterParameter(node *tsitter.Node, env environment) {
	visible := position(node, false)
	if parameter := child(node, "parameter_with_optional_type"); parameter != nil {
		name := child(parameter, "simple_identifier")
		if slot := b.bind(name, env, basetypes.LexicalParameter, visible); slot >= 0 {
			b.Snapshot.Bindings[slot].TypeName = declaredType(parameter, b.source)
		}
		return
	}
	b.AddBinding(basetypes.LexicalBindingFact{Name: "value", ScopeID: env.scope, Kind: basetypes.LexicalParameter, VisibleFrom: visible, InitializedAt: &visible, Implicit: true})
}

// defaultValue identifies a sibling default expression through its actual equals token.
func (b *builder) defaultValue(parameter *tsitter.Node) *tsitter.Node {
	next := parameter.NextNamedSibling()
	if next == nil || next.Type() == "parameter" || next.Type() == "parameter_modifiers" {
		return nil
	}
	between := b.source[parameter.EndByte():next.StartByte()]
	if !strings.Contains(string(between), "=") {
		return nil
	}
	return next
}
