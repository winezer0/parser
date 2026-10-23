package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// lambda keeps explicit parameters and possible implicit it in the lambda's own environment.
func (b *builder) lambda(node *tsitter.Node, env environment) {
	parent := env.scope
	if possibleReceiverLambda(node) {
		parent = b.receiverLambdaParent(node, env)
	}
	scope := b.AddScope(parent, basetypes.LexicalFunction, position(node, false), position(node, true))
	b.Snapshot.Scopes[scope-1].Deferred = true
	local := environment{scope: scope, ordered: true}
	if params := child(node, "lambda_parameters"); params != nil {
		for i := 0; i < int(params.NamedChildCount()); i++ {
			b.pattern(params.NamedChild(i), local, position(node, false), basetypes.LexicalParameter)
		}
	} else if !hasArrow(node) {
		b.AddBinding(basetypes.LexicalBindingFact{Name: "it", ScopeID: scope, Kind: basetypes.LexicalParameter, VisibleFrom: position(node, false), Ordered: true, Implicit: true})
	}
	if body := child(node, "statements"); body != nil {
		b.walk(body, local)
	}
}

// hasArrow distinguishes an explicit zero-parameter lambda from inferred arity.
func hasArrow(node *tsitter.Node) bool {
	for i := 0; i < int(node.ChildCount()); i++ {
		if c := node.Child(i); c != nil && c.Type() == "->" {
			return true
		}
	}
	return false
}

// control limits loop, exception and subject bindings to their evaluation regions.
func (b *builder) control(node *tsitter.Node, env environment) {
	switch node.Type() {
	case "for_statement":
		b.forLoop(node, env)
	case "catch_block":
		scope := b.AddScope(env.scope, basetypes.LexicalClause, position(node, false), position(node, true))
		local := environment{scope: scope, ordered: true}
		name := child(node, "simple_identifier")
		if slot := b.bind(name, local, basetypes.LexicalParameter, position(node, false)); slot >= 0 {
			b.Snapshot.Bindings[slot].TypeName = declaredType(node, b.source)
		}
		if body := child(node, "statements"); body != nil {
			b.walk(body, local)
		}
	case "when_expression":
		scope := b.AddScope(env.scope, basetypes.LexicalControl, position(node, false), position(node, true))
		local := environment{scope: scope, ordered: true}
		if subject := child(node, "when_subject"); subject != nil {
			b.pattern(child(subject, "variable_declaration"), local, position(subject, true), basetypes.LexicalVariable)
		}
		b.children(node, local)
	}
}

// forLoop evaluates the iterable before introducing body-local destructuring names.
func (b *builder) forLoop(node *tsitter.Node, env environment) {
	body := child(node, "control_structure_body")
	if body == nil {
		b.Incomplete("Kotlin for loop has no body")
		return
	}
	scope := b.AddScope(env.scope, basetypes.LexicalControl, position(body, false), position(body, true))
	local := environment{scope: scope, ordered: true}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		switch c.Type() {
		case "variable_declaration", "multi_variable_declaration":
			b.pattern(c, local, position(body, false), basetypes.LexicalVariable)
		case "control_structure_body":
			b.walk(c, local)
		default:
			b.walk(c, env)
		}
	}
}
