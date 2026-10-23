package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// patternIf models a direct declaration pattern and its successful conjunction path.
func (b *builder) patternIf(node *tsitter.Node, parent int) {
	condition := node.ChildByFieldName("condition")
	patternTest := condition
	var right *tsitter.Node
	if condition != nil && condition.Type() == "binary_expression" && b.text(condition.ChildByFieldName("operator")) == "&&" {
		patternTest = condition.ChildByFieldName("left")
		right = condition.ChildByFieldName("right")
	}
	if patternTest == nil || patternTest.Type() != "is_pattern_expression" {
		b.children(node, parent)
		return
	}
	pattern := patternTest.ChildByFieldName("pattern")
	if pattern == nil || pattern.Type() != "declaration_pattern" || pattern.ChildByFieldName("name") == nil {
		b.children(node, parent)
		return
	}
	name := pattern.ChildByFieldName("name")
	b.bind(name, parent, bindingSpec{kind: basetypes.LexicalVariable, typeName: b.text(pattern.ChildByFieldName("type"))})
	index, exists := b.Binding(parent, b.text(name))
	if !exists {
		return
	}
	if b.Snapshot.Bindings[index].Declaration != position(name, false) || b.Snapshot.Bindings[index].InitializedAt == nil {
		b.Incomplete("conflicting C# pattern declaration")
		return
	}
	b.visit(patternTest.ChildByFieldName("expression"), parent)
	if right != nil {
		b.matchedPatternRegion(right, parent, index)
	}
	b.matchedPatternRegion(node.ChildByFieldName("consequence"), parent, index)
	b.visit(node.ChildByFieldName("alternative"), parent)
	b.AddEvent(index, basetypes.LexicalBindingEvent{At: position(node, true), State: basetypes.LexicalUnknown})
}

// matchedPatternRegion retains the original name-token identity on the true path.
func (b *builder) matchedPatternRegion(node *tsitter.Node, parent, index int) {
	if node == nil {
		return
	}
	scope := b.scope(node, parent, basetypes.LexicalControl)
	fact := b.Snapshot.Bindings[index]
	fact.ScopeID = scope
	fact.VisibleFrom = position(node, false)
	initialized := fact.VisibleFrom
	fact.InitializedAt = &initialized
	fact.Events = nil
	fact.Stable = true
	b.AddBinding(fact)
	b.visit(node, scope)
}
