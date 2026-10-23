package jsts

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// class separates class-name TDZ from initialization and deferred instance execution.
func (b *lexicalBuilder) class(node *sitter.Node, state lexicalWalk) {
	name, body := node.ChildByFieldName("name"), node.ChildByFieldName("body")
	end := lexicalPosition(node, true)
	if name != nil && node.Type() == "class_declaration" {
		b.slot(name, state.scope, basetypes.LexicalType, &end)
	}
	id := b.AddScope(state.scope, basetypes.LexicalClass, lexicalPosition(node, false), end)
	if name != nil {
		index := b.slot(name, id, basetypes.LexicalType, &end)
		b.Snapshot.Bindings[index].Stable = true
	}
	state.scope, state.strict = id, true
	start := lexicalPosition(node, false)
	state.phaseStart = &start
	lexicalChildren(node, func(child *sitter.Node) {
		if body == nil || !child.Equal(body) {
			b.walk(child, state)
		}
	})
	lexicalChildren(body, func(element *sitter.Node) { b.classElement(element, name, state) })
}

// classElement assigns keys, initializers, methods, and static blocks their real environments.
func (b *lexicalBuilder) classElement(node, name *sitter.Node, state lexicalWalk) {
	switch node.Type() {
	case "field_definition", "public_field_definition":
		key := node.ChildByFieldName("property")
		if key == nil {
			key = node.ChildByFieldName("name")
		}
		if key != nil && key.Type() == "computed_property_name" {
			b.walk(key, state)
		}
		value := node.ChildByFieldName("value")
		if value != nil {
			b.classInitializer(value, name, state, !staticElement(node))
		}
	case "class_static_block":
		body := node.ChildByFieldName("body")
		if body != nil {
			b.classInitializer(body, name, state, false)
		}
	default:
		b.walk(node, state)
	}
}

// classInitializer gives an initialized class self-name to one element's execution environment.
func (b *lexicalBuilder) classInitializer(node, name *sitter.Node, state lexicalWalk, deferred bool) {
	id := b.AddScope(state.scope, basetypes.LexicalBlock, lexicalPosition(node, false), lexicalPosition(node, true))
	b.Snapshot.Scopes[id-1].Deferred = deferred
	if name != nil {
		start := lexicalPosition(node, false)
		index := b.slot(name, id, basetypes.LexicalType, &start)
		b.Snapshot.Bindings[index].Stable = true
	}
	state.scope, state.variable = id, id
	if deferred {
		state.phaseStart = nil
	}
	if node.Type() == "statement_block" {
		lexicalChildren(node, func(child *sitter.Node) { b.walk(child, state) })
	} else {
		b.walk(node, state)
	}
}

// staticElement reads the actual modifier rather than a field name containing static.
func staticElement(node *sitter.Node) bool {
	for i := 0; i < int(node.ChildCount()); i++ {
		if node.Child(i).Type() == "static" {
			return true
		}
	}
	return false
}
