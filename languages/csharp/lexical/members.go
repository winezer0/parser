package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// property separates accessor parameters and implicit value from member lookup.
func (b *builder) property(node *tsitter.Node, scope int) {
	typeName := b.text(node.ChildByFieldName("type"))
	b.bind(node.ChildByFieldName("name"), scope, bindingSpec{kind: basetypes.LexicalField, typeName: typeName, ready: true})
	if accessors := node.ChildByFieldName("accessors"); accessors != nil {
		for i := 0; i < int(accessors.NamedChildCount()); i++ {
			b.accessor(accessors.NamedChild(i), node, scope)
		}
	}
	value := node.ChildByFieldName("value")
	if value == nil {
		return
	}
	if value.Type() == "arrow_expression_clause" {
		scope = b.scope(value, scope, basetypes.LexicalFunction)
		b.parameters(node.ChildByFieldName("parameters"), scope)
	}
	b.visit(value, scope)
}

// accessor creates exactly the environment in which its body executes.
func (b *builder) accessor(node, owner *tsitter.Node, parent int) {
	if node.Type() != "accessor_declaration" {
		b.Incomplete("unsupported C# accessor syntax")
		return
	}
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	scope := b.scope(body, parent, basetypes.LexicalFunction)
	b.parameters(owner.ChildByFieldName("parameters"), scope)
	name := b.text(node.ChildByFieldName("name"))
	if name == "set" || name == "init" || name == "add" || name == "remove" {
		at := position(body, false)
		b.AddBinding(basetypes.LexicalBindingFact{Name: "value", ScopeID: scope, Kind: basetypes.LexicalParameter, VisibleFrom: at, InitializedAt: &at, TypeName: b.text(owner.ChildByFieldName("type")), Stable: true, Implicit: true})
	}
	b.visitBody(body, scope)
}

// delegateType records a type declaration without leaking signature parameters.
func (b *builder) delegateType(node *tsitter.Node, parent int) {
	name := node.ChildByFieldName("name")
	for _, namespace := range []string{"", basetypes.LexicalNamespaceType} {
		b.bind(name, parent, bindingSpec{kind: basetypes.LexicalType, namespace: namespace, typeName: b.text(name), ready: true})
	}
	scope := b.scope(node, parent, basetypes.LexicalClass)
	if parameters := node.ChildByFieldName("type_parameters"); parameters != nil {
		b.children(parameters, scope)
	}
}
