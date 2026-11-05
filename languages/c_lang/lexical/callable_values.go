package lexical

import (
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

const (
	cCallableIdentifier            = "identifier"
	cCallableAssignment            = "assignment_expression"
	cCallableLeft                  = "left"
	cCallableRight                 = "right"
	cCallableOperator              = "operator"
	cCallableAssign                = "="
	cCallableSnapshotFailure       = "invalid C callable binding snapshot"
	cCallableFunction              = "function_definition"
	cCallableIf                    = "if_statement"
	cCallableSwitch                = "switch_statement"
	cCallableConditionalExpression = "conditional_expression"
	cCallableFor                   = "for_statement"
	cCallableWhile                 = "while_statement"
	cCallableDo                    = "do_statement"
)

// callableValue records an exact visible function declaration instead of matching graph names.
func (b *builder) callableValue(value *tsitter.Node, at basetypes.LexicalPosition) basetypes.LexicalBindingEvent {
	event := basetypes.LexicalBindingEvent{At: at, State: basetypes.LexicalBound}
	if value == nil || value.Type() != cCallableIdentifier {
		return event
	}
	selected := b.callableLookup(value)
	if selected.State == basetypes.LexicalBound && !selected.Dynamic && !selected.Deferred && selected.Binding.Kind == basetypes.LexicalFunction {
		event.CallableDeclaration = selected.Binding.Declaration
	}
	return event
}

// callableLookup queries only declarations already observed in the current source walk.
func (b *builder) callableLookup(reference *tsitter.Node) basetypes.LexicalLookup {
	index, err := shared.New(b.Snapshot)
	if err != nil {
		b.Incomplete(cCallableSnapshotFailure)
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	return index.Lookup(b.text(reference), position(reference, false))
}

// callableAssignment clears obsolete targets and preserves conditional-write uncertainty.
func (b *builder) callableAssignment(node *tsitter.Node, scope int) {
	b.children(node, scope)
	name := node.ChildByFieldName(cCallableLeft)
	if name == nil || name.Type() != cCallableIdentifier {
		return
	}
	selected := b.callableLookup(name)
	for index := range b.Snapshot.Bindings {
		binding := &b.Snapshot.Bindings[index]
		if binding.ScopeID != selected.Binding.ScopeID || binding.Declaration != selected.Binding.Declaration || binding.Name != b.text(name) {
			continue
		}
		event := b.callableValue(node.ChildByFieldName(cCallableRight), position(node, true))
		if cCallableConditional(node) || b.text(node.ChildByFieldName(cCallableOperator)) != cCallableAssign {
			event.State, event.CallableDeclaration = basetypes.LexicalUnknown, basetypes.LexicalPosition{}
		}
		binding.Stable = false
		binding.Events = append(binding.Events, event)
		return
	}
}

// cCallableConditional rejects certainty across branches and loop bodies.
func cCallableConditional(node *tsitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case cCallableFunction:
			return false
		case cCallableIf, cCallableSwitch, cCallableConditionalExpression, cCallableFor, cCallableWhile, cCallableDo:
			return true
		}
	}
	return false
}
