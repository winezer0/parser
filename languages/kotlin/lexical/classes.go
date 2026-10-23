package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// class separates member lookup from constructor-parameter initialization lookup.
func (b *builder) class(node *tsitter.Node, env environment) {
	name := child(node, "type_identifier")
	if name == nil {
		name = child(node, "simple_identifier")
	}
	b.bind(name, env, basetypes.LexicalType, b.visibility(node, env))
	parent := env.scope
	if child(node, "delegation_specifier") != nil {
		parent = b.receiverBoundary(node, parent)
	}
	members := b.AddScope(parent, basetypes.LexicalClass, position(node, false), position(node, true))
	b.bind(name, environment{scope: members}, basetypes.LexicalType, position(node, false))
	initialization := b.AddScope(members, basetypes.LexicalBlock, position(node, false), position(node, true))
	b.constructorParameters(child(node, "primary_constructor"), initialization, members)
	b.typeParameters(node, environment{scope: members})
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c.Type() == "delegation_specifier" {
			b.walk(c, environment{scope: initialization})
		}
	}
	for _, kind := range []string{"class_body", "enum_class_body"} {
		if body := child(node, kind); body != nil {
			b.children(body, environment{scope: initialization, memberScope: members})
		}
	}
}

// constructorParameters gives val/var parameters both constructor and member identities.
func (b *builder) constructorParameters(constructor *tsitter.Node, initialization, members int) {
	if constructor == nil {
		return
	}
	for i := 0; i < int(constructor.NamedChildCount()); i++ {
		parameter := constructor.NamedChild(i)
		if parameter.Type() != "class_parameter" {
			continue
		}
		name := child(parameter, "simple_identifier")
		visible := b.Snapshot.Scopes[initialization-1].Start
		b.constructorParameter(parameter, name, environment{scope: initialization}, visible, basetypes.LexicalParameter)
		if child(parameter, "binding_pattern_kind") != nil {
			b.constructorParameter(parameter, name, environment{scope: members}, visible, basetypes.LexicalField)
		}
	}
	for i := 0; i < int(constructor.NamedChildCount()); i++ {
		parameter := constructor.NamedChild(i)
		if parameter.Type() == "class_parameter" {
			b.children(parameter, environment{scope: initialization})
		}
	}
}

// constructorParameter retains static type evidence and source initialization order.
func (b *builder) constructorParameter(parameter, name *tsitter.Node, env environment, visible basetypes.LexicalPosition, kind string) {
	if slot := b.bind(name, env, kind, visible); slot >= 0 {
		initialized := position(parameter, true)
		binding := &b.Snapshot.Bindings[slot]
		binding.InitializedAt = &initialized
		binding.TypeName = declaredType(parameter, b.source)
	}
}
