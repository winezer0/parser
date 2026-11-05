package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	javaCallableLiteral = "lambda_expression"
	javaCallableRight   = "right"
)

// callableInitializer records the literal identity independently of the functional interface's type.
func (b *builder) callableInitializer(name, value *tsitter.Node, env environment) {
	if value == nil || value.Type() != javaCallableLiteral {
		return
	}
	index, ok := b.BindingNamespace(env.scope, name.Content(b.source), basetypes.LexicalNamespaceValue)
	if !ok {
		return
	}
	b.AddEvent(index, basetypes.LexicalBindingEvent{At: position(value, true), State: basetypes.LexicalBound, CallableDeclaration: position(value, false)})
}

// callableWriteEvent clears previous literal identity unless this write proves a new one.
func callableWriteEvent(node *tsitter.Node, state string) basetypes.LexicalBindingEvent {
	event := basetypes.LexicalBindingEvent{At: position(node, true), State: state}
	if value := node.ChildByFieldName(javaCallableRight); state == basetypes.LexicalBound && value != nil && value.Type() == javaCallableLiteral {
		event.CallableDeclaration = position(value, false)
	}
	return event
}
