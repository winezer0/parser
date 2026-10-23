package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
	"sort"
)

type patternSet map[string]basetypes.LexicalBindingFact
type outcomes struct{ yes, no patternSet }

// union combines declarations known to match along the same path.
func union(a, c patternSet) patternSet {
	result := patternSet{}
	for k, v := range a {
		result[k] = v
	}
	for k, v := range c {
		result[k] = v
	}
	return result
}

// intersection retains only identical declarations shared by all reaching paths.
func intersection(a, c patternSet) patternSet {
	result := patternSet{}
	for k, v := range a {
		if other, ok := c[k]; ok && v.Declaration == other.Declaration {
			result[k] = v
		}
	}
	return result
}

// flowScope copies declaration identities into the region where they definitely match.
func (b *builder) flowScope(env environment, start, end basetypes.LexicalPosition, facts patternSet) environment {
	if len(facts) == 0 {
		return env
	}
	own := environment{scope: b.AddScope(env.scope, basetypes.LexicalControl, start, end)}
	names := make([]string, 0, len(facts))
	for name := range facts {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fact := facts[name]
		fact.ScopeID, fact.VisibleFrom, fact.InitializedAt = own.scope, start, &start
		b.AddBinding(fact)
	}
	return own
}

// condition follows short-circuit evaluation and returns definite match outcomes.
func (b *builder) condition(node *tsitter.Node, env environment) outcomes {
	if node == nil {
		return outcomes{}
	}
	switch node.Type() {
	case "parenthesized_expression":
		return b.condition(node.NamedChild(0), env)
	case "unary_expression":
		child := node.ChildByFieldName("operand")
		if child == nil && node.NamedChildCount() > 0 {
			child = node.NamedChild(0)
		}
		got := b.condition(child, env)
		if op := node.ChildByFieldName("operator"); op != nil && op.Content(b.source) == "!" {
			return outcomes{yes: got.no, no: got.yes}
		}
		return outcomes{}
	case "instanceof_expression":
		b.children(node, env)
		name := node.ChildByFieldName("name")
		if name == nil {
			return outcomes{}
		}
		raw := ""
		if typ := node.ChildByFieldName("right"); typ != nil {
			raw = typ.Content(b.source)
		}
		fact := basetypes.LexicalBindingFact{Name: name.Content(b.source), Namespace: basetypes.LexicalNamespaceValue, Kind: basetypes.LexicalVariable, Declaration: position(name, false), TypeName: raw, Stable: true, Ordered: true}
		return outcomes{yes: patternSet{fact.Name: fact}}
	case "binary_expression":
		return b.binary(node, env)
	default:
		b.visitOrdinary(node, env)
	}
	return outcomes{}
}

// visitOrdinary descends expressions without recursively redispatching the same node.
func (b *builder) visitOrdinary(node *tsitter.Node, env environment) { b.children(node, env) }

// binary gives only the selected short-circuit outcome to the right operand.
func (b *builder) binary(node *tsitter.Node, env environment) outcomes {
	left, right, operator := node.ChildByFieldName("left"), node.ChildByFieldName("right"), node.ChildByFieldName("operator")
	if left == nil || right == nil || operator == nil {
		b.children(node, env)
		return outcomes{}
	}
	op := operator.Content(b.source)
	first := b.condition(left, env)
	if op != "&&" && op != "||" {
		b.condition(right, env)
		return outcomes{}
	}
	assumptions := first.yes
	if op == "||" {
		assumptions = first.no
	}
	own := b.flowScope(env, position(right, false), position(right, true), assumptions)
	second := b.condition(right, own)
	if op == "&&" {
		return outcomes{yes: union(first.yes, second.yes), no: intersection(first.no, union(first.yes, second.no))}
	}
	return outcomes{yes: intersection(first.yes, union(first.no, second.yes)), no: union(first.no, second.no)}
}

// conditional assigns patterns to true/false branches and reports normal completion facts.
func (b *builder) conditional(node *tsitter.Node, env environment) patternSet {
	got := b.condition(node.ChildByFieldName("condition"), env)
	yes, no := node.ChildByFieldName("consequence"), node.ChildByFieldName("alternative")
	b.branch(yes, env, got.yes)
	b.branch(no, env, got.no)
	if abrupt(yes) && no == nil {
		return got.no
	}
	if abrupt(yes) && !abrupt(no) {
		return got.no
	}
	if abrupt(no) && !abrupt(yes) {
		return got.yes
	}
	return nil
}

// branch visits a statement in its definite match region.
func (b *builder) branch(node *tsitter.Node, env environment, facts patternSet) {
	if node != nil {
		b.visit(node, b.flowScope(env, position(node, false), position(node, true), facts))
	}
}

// abrupt recognizes unconditional return/throw and terminal blocks conservatively.
func abrupt(node *tsitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "return_statement", "throw_statement":
		return true
	case "block":
		if node.NamedChildCount() > 0 {
			return abrupt(node.NamedChild(int(node.NamedChildCount()) - 1))
		}
	}
	return false
}
