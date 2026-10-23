package lexical

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// enclosingLookup skips class dictionaries, which are not enclosing lexical function scopes.
func (b *builder) enclosingLookup(scope int) int {
	for scope != 0 && b.Snapshot.Scopes[scope-1].Kind == basetypes.LexicalClass {
		scope = b.Snapshot.Scopes[scope-1].ParentID
	}
	return scope
}

// callable walks header expressions in the outer scope and classifies the body independently.
func (b *builder) callable(node *sitter.Node, state walkState) {
	if name := node.ChildByFieldName("name"); name != nil && node.Type() != "lambda" {
		kind := basetypes.LexicalFunction
		if node.Type() == "class_definition" {
			kind = basetypes.LexicalType
		}
		b.writeNames([]*sitter.Node{name}, node, kind, basetypes.LexicalBound, state)
	}
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	children(node, func(child *sitter.Node) {
		if !child.Equal(body) {
			b.walk(child, state)
		}
	})
	kind := basetypes.LexicalFunction
	if node.Type() == "class_definition" {
		kind = basetypes.LexicalClass
	}
	id := b.AddScope(state.scope, kind, position(body, false), position(body, true))
	parent := b.enclosingLookup(state.scope)
	b.Snapshot.Scopes[id-1].LookupParentID = &parent
	b.Snapshot.Scopes[id-1].Deferred = kind == basetypes.LexicalFunction
	b.directives(body, id)
	if kind == basetypes.LexicalFunction {
		b.parameters(node.ChildByFieldName("parameters"), id)
	}
	b.collect(body, id)
	b.walk(body, walkState{scope: id})
}

// parameters starts parameter slots at body evaluation, leaving defaults in the parent scope.
func (b *builder) parameters(node *sitter.Node, scope int) {
	for _, name := range boundNames(node) {
		if _, redirected := b.redirects[scope][name.Content(b.src)]; redirected {
			b.Incomplete("parameter conflicts with a Python name directive: " + name.Content(b.src))
			continue
		}
		index := b.declare(name, scope, basetypes.LexicalParameter)
		start := b.Snapshot.Scopes[scope-1].Start
		b.Snapshot.Bindings[index].InitializedAt = &start
	}
}

// comprehension separates the first iterable from the implicit iteration scope.
func (b *builder) comprehension(node *sitter.Node, state walkState) {
	id := b.AddScope(state.scope, basetypes.LexicalComprehension, position(node, false), position(node, true))
	parent := b.enclosingLookup(state.scope)
	b.Snapshot.Scopes[id-1].LookupParentID = &parent
	b.Snapshot.Scopes[id-1].Deferred = node.Type() == "generator_expression"
	var clauses []*sitter.Node
	children(node, func(child *sitter.Node) {
		if child.Type() == "for_in_clause" {
			clauses = append(clauses, child)
		}
	})
	for _, clause := range clauses {
		for _, name := range boundNames(clause.ChildByFieldName("left")) {
			index := b.declare(name, id, basetypes.LexicalVariable)
			start := b.Snapshot.Scopes[id-1].Start
			b.Snapshot.Bindings[index].InitializedAt = &start
		}
	}
	for i, clause := range clauses {
		b.iterable(clause.ChildByFieldName("right"), clauses[i:], id, state, i == 0)
	}
	children(node, func(child *sitter.Node) {
		if child.Type() == "for_in_clause" {
			return
		}
		b.walk(child, walkState{scope: id, joins: []*sitter.Node{node}})
	})
}

// iterable gives later iterable expressions uninitialized views of not-yet-bound targets.
func (b *builder) iterable(node *sitter.Node, pending []*sitter.Node, scope int, outer walkState, first bool) {
	if node == nil {
		return
	}
	if first {
		id := b.AddScope(scope, basetypes.LexicalClause, position(node, false), position(node, true))
		parent := outer.scope
		b.Snapshot.Scopes[id-1].LookupParentID = &parent
		b.walk(node, walkState{scope: id})
		return
	}
	id := b.AddScope(scope, basetypes.LexicalClause, position(node, false), position(node, true))
	for _, clause := range pending {
		for _, name := range boundNames(clause.ChildByFieldName("left")) {
			b.declare(name, id, basetypes.LexicalVariable)
		}
	}
	b.walk(node, walkState{scope: id})
}

// walrusScope routes comprehension assignment expressions to their enclosing code block.
func (b *builder) walrusScope(scope int) int {
	for scope != 0 {
		kind := b.Snapshot.Scopes[scope-1].Kind
		if kind != basetypes.LexicalComprehension && kind != basetypes.LexicalClause {
			return scope
		}
		scope = b.Snapshot.Scopes[scope-1].ParentID
	}
	return 1
}
