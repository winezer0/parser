package lexical

import (
	"maps"
	"slices"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// assignmentNames records syntax write slots while excluding deferred callable bodies.
func assignmentNames(node *tsitter.Node, source []byte) map[string]*tsitter.Node {
	result := map[string]*tsitter.Node{}
	collectAssignments(node, result, source)
	return result
}

// collectAssignments visits direct execution syntax without selecting declarations.
func collectAssignments(node *tsitter.Node, result map[string]*tsitter.Node, source []byte) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "function_definition", "method_declaration", "anonymous_function", "arrow_function":
		return
	}
	if node.Type() == "assignment_expression" {
		if left := variable(node.ChildByFieldName("left")); left != nil {
			result[left.Content(source)] = left
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		collectAssignments(node.NamedChild(i), result, source)
	}
}

// unknownWrites creates query-visible uncertainty for potentially skipped or exceptional effects.
func (b *builder) unknownWrites(node *tsitter.Node, scope int, at basetypes.LexicalPosition) {
	names := assignmentNames(node, b.source)
	for _, key := range slices.Sorted(maps.Keys(names)) {
		name := names[key]
		selected := b.lookup(b.text(name), "", name).Binding
		if selected.Name == "" {
			selected = basetypes.LexicalBindingFact{Name: b.text(name), Kind: basetypes.LexicalVariable, Declaration: position(name, false)}
		}
		selected.ScopeID, selected.VisibleFrom, selected.Ordered, selected.Stable = scope, at, true, false
		selected.TypeName, selected.InitializedAt, selected.CallableDeclaration = "", nil, nil
		b.add(selected)
	}
}

// armEndsDirectly distinguishes guaranteed terminators from conditional exits.
func armEndsDirectly(arm *tsitter.Node, leavesSwitch bool) bool {
	if arm == nil || arm.NamedChildCount() == 0 {
		return false
	}
	last := arm.NamedChild(int(arm.NamedChildCount()) - 1)
	if last.Type() == "return_statement" {
		return true
	}
	if last.Type() == "break_statement" {
		return !leavesSwitch
	}
	return last.Type() == "expression_statement" && last.NamedChildCount() > 0 && last.NamedChild(0).Type() == "throw_expression"
}

// seedArm accounts for prior labels, fallthrough writes, and exceptional execution paths.
func (b *builder) seedArm(control *tsitter.Node, arms []*tsitter.Node, index, scope int) {
	at := b.Snapshot.Scopes[scope-1].Start
	for i, other := range arms {
		switch control.Type() {
		case "try_statement":
			if i < index {
				b.unknownWrites(other, scope, at)
			}
		case "switch_statement":
			if i < index || arms[index].Type() == "default_statement" {
				b.unknownWrites(other.ChildByFieldName("value"), scope, at)
			}
			if i < index && fallthroughReaches(arms, i, index) {
				b.unknownWrites(other, scope, at)
			}
		case "match_expression":
			if i < index || arms[index].Type() == "match_default_expression" {
				b.unknownWrites(other.ChildByFieldName("conditional_expressions"), scope, at)
			}
		}
	}
}

// fallthroughReaches rejects paths stopped by any intervening unconditional terminator.
func fallthroughReaches(arms []*tsitter.Node, from, to int) bool {
	for index := from; index < to; index++ {
		if armEndsDirectly(arms[index], false) {
			return false
		}
	}
	return true
}

// visitArm keeps label evaluation distinct from a body reachable through fallthrough.
func (b *builder) visitArm(control, arm *tsitter.Node, scope int) {
	label := arm.ChildByFieldName("value")
	if control.Type() != "switch_statement" || label == nil {
		b.children(arm, scope)
		return
	}
	b.visit(label, scope)
	b.unknownWrites(label, scope, position(label, true))
	for i := 0; i < int(arm.NamedChildCount()); i++ {
		child := arm.NamedChild(i)
		if !child.Equal(label) {
			b.visit(child, scope)
		}
	}
}
