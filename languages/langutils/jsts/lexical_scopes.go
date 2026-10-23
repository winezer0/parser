package jsts

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// callable builds distinct parameter and body environments so defaults cannot see body var names.
func (b *lexicalBuilder) callable(node *sitter.Node, state lexicalWalk) {
	declaration := node.Type() == "function_declaration" || node.Type() == "generator_function_declaration"
	name := node.ChildByFieldName("name")
	if declaration && name != nil {
		b.functionDeclaration(name, state)
	}
	params := node.ChildByFieldName("parameters")
	if params == nil {
		params = node.ChildByFieldName("parameter")
	}
	start := lexicalPosition(node, false)
	if node.Type() == "method_definition" && params != nil {
		b.walk(name, state)
		start = lexicalPosition(params, false)
	}
	id := b.AddScope(state.scope, basetypes.LexicalFunction, start, lexicalPosition(node, true))
	b.Snapshot.Scopes[id-1].Deferred = deferredCallable(node)
	if !declaration && name != nil && node.Type() != "method_definition" {
		start := b.Snapshot.Scopes[id-1].Start
		index := b.slot(name, id, basetypes.LexicalFunction, &start)
		b.Snapshot.Bindings[index].Stable = true
	}
	lexicalChildren(params, func(param *sitter.Node) { b.parameter(param, id) })
	if params != nil && params.Type() == "identifier" {
		b.parameter(params, id)
	}
	inner := lexicalWalk{scope: id, variable: id, strict: state.strict, phaseStart: state.phaseStart}
	b.walk(params, inner)
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	inner.strict = inner.strict || strictDirective(body, b.src)
	if body.Type() == "statement_block" {
		inner.scope = b.AddScope(id, basetypes.LexicalBlock, lexicalPosition(body, false), lexicalPosition(body, true))
		inner.variable = inner.scope
		lexicalChildren(body, func(child *sitter.Node) { b.walk(child, inner) })
	} else {
		b.walk(body, inner)
	}
}

// functionDeclaration models lexical hoisting and conservative Annex B script bindings.
func (b *lexicalBuilder) functionDeclaration(name *sitter.Node, state lexicalWalk) {
	start := b.Snapshot.Scopes[state.scope-1].Start
	index := b.slot(name, state.scope, basetypes.LexicalFunction, &start)
	if state.scope == 1 {
		b.globalSlots[name.Content(b.src)] = index
	}
	b.Snapshot.Bindings[index].Stable = len(b.Snapshot.Bindings[index].Events) == 0
	b.Snapshot.Bindings[index].Kind = basetypes.LexicalFunction
	b.Snapshot.Bindings[index].Declaration = lexicalPosition(name, false)
	b.Snapshot.Bindings[index].InitializedAt = &start
	if !state.strict && state.scope != state.variable {
		outer := b.slot(name, state.variable, basetypes.LexicalVariable, nil)
		if state.variable == 1 {
			b.globalSlots[name.Content(b.src)] = outer
		}
		b.Snapshot.Bindings[outer].Stable = false
		b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, "sloppy-script block function may introduce an outer binding")
	}
}

// parameter preserves TDZ until each full default initializer has completed.
func (b *lexicalBuilder) parameter(node *sitter.Node, scope int) {
	for _, name := range BindingIdentifiers(node) {
		initialized := lexicalPosition(node, true)
		index := b.slot(name, scope, basetypes.LexicalParameter, &initialized)
		if typ := node.ChildByFieldName("type"); typ != nil {
			b.Snapshot.Bindings[index].TypeName = typ.Content(b.src)
		}
	}
}

// immediateCallable recognizes direct IIFEs without guessing when named closures execute.
func immediateCallable(node *sitter.Node) bool {
	parent := node.Parent()
	for parent != nil && parent.Type() == "parenthesized_expression" {
		parent = parent.Parent()
	}
	if parent == nil || parent.Type() != "call_expression" {
		return false
	}
	fn := parent.ChildByFieldName("function")
	return fn != nil && fn.StartByte() <= node.StartByte() && fn.EndByte() >= node.EndByte()
}

// deferredCallable keeps generators and async continuations independent of call-expression placement.
func deferredCallable(node *sitter.Node) bool {
	if node.Type() == "generator_function" || node.Type() == "generator_function_declaration" {
		return true
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		if node.Child(i).Type() == "async" {
			return true
		}
	}
	return !immediateCallable(node)
}
