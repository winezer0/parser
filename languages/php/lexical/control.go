package lexical

import (
	"maps"
	"slices"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// control isolates branch evidence and conservatively joins versions into the enclosing slot.
func (b *builder) control(node *tsitter.Node, parent int) {
	if node.Type() == "foreach_statement" {
		b.foreach(node, parent)
		return
	}
	arms := controlArms(node)
	if len(arms) == 0 {
		b.children(node, parent)
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if !containsArm(arms, child) {
			b.visit(child, parent)
			if node.Type() == "for_statement" && node.ChildByFieldName("update") != nil && child.Equal(node.ChildByFieldName("update")) {
				b.unknownWrites(child, parent, position(child, true))
			}
		}
	}
	states := make([]map[string]basetypes.LexicalBindingFact, 0, len(arms))
	for index, arm := range arms {
		own := b.scope(arm, parent, basetypes.LexicalControl)
		b.seedArm(node, arms, index, own)
		if arm.Type() == "catch_clause" {
			b.catch(arm, own)
		}
		b.visitArm(node, arm, own)
		if node.Type() != "switch_statement" || !armEndsDirectly(arm, true) {
			states = append(states, b.versions(own))
		}
	}
	exhaustive := node.Type() == "if_statement" && node.ChildByFieldName("alternative") != nil
	if node.Type() == "match_expression" {
		exhaustive = true
	}
	if node.Type() == "switch_statement" {
		for _, arm := range arms {
			if arm.Type() == "default_statement" {
				exhaustive = true
			}
		}
	}
	b.join(node, parent, states, exhaustive)
	if node.Type() == "for_statement" {
		b.unknownWrites(node, parent, position(node, true))
	}
}

// controlArms returns mutually exclusive or potentially skipped statement environments.
func controlArms(node *tsitter.Node) []*tsitter.Node {
	var result []*tsitter.Node
	switch node.Type() {
	case "if_statement":
		for _, field := range []string{"body", "alternative"} {
			if child := node.ChildByFieldName(field); child != nil {
				result = append(result, child)
			}
		}
	case "while_statement", "do_statement", "for_statement":
		if body := node.ChildByFieldName("body"); body != nil {
			result = append(result, body)
		}
	case "try_statement":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			result = append(result, node.NamedChild(i))
		}
	case "switch_statement", "match_expression":
		body := node.ChildByFieldName("body")
		if body != nil {
			for i := 0; i < int(body.NamedChildCount()); i++ {
				result = append(result, body.NamedChild(i))
			}
		}
	}
	return result
}

// containsArm prevents visiting a branch container a second time in its parent environment.
func containsArm(arms []*tsitter.Node, node *tsitter.Node) bool {
	for _, arm := range arms {
		if node.StartByte() <= arm.StartByte() && node.EndByte() >= arm.EndByte() {
			return true
		}
	}
	return false
}

// versions returns producer-local branch outcomes, never resolving a consumer name.
func (b *builder) versions(scope int) map[string]basetypes.LexicalBindingFact {
	result := map[string]basetypes.LexicalBindingFact{}
	for _, fact := range b.Snapshot.Bindings {
		if fact.ScopeID == scope && fact.Namespace == "" && !fact.Implicit {
			result[fact.Name] = fact
		}
	}
	return result
}

// join preserves a concrete receiver only when every reachable alternative agrees.
func (b *builder) join(node *tsitter.Node, parent int, states []map[string]basetypes.LexicalBindingFact, exhaustive bool) {
	names := map[string]bool{}
	for _, state := range states {
		for name := range state {
			names[name] = true
		}
	}
	// Different names have independent lookup slots; emit them in a stable wire order.
	for _, name := range slices.Sorted(maps.Keys(names)) {
		b.joinName(node, parent, name, states, exhaustive)
	}
}

// joinName records a conservative post-control version with the original variable slot identity.
func (b *builder) joinName(node *tsitter.Node, parent int, name string, states []map[string]basetypes.LexicalBindingFact, exhaustive bool) {
	baseline := b.lookup(name, "", node).Binding
	var selected basetypes.LexicalBindingFact
	known := true
	for _, state := range states {
		fact, exists := state[name]
		if !exists {
			fact = baseline
		}
		if selected.Name == "" {
			selected = fact
		} else if selected.TypeName != fact.TypeName || fact.InitializedAt == nil {
			known = false
		}
		if fact.Name == "" {
			known = false
		}
	}
	if selected.Name == "" {
		return
	}
	if !exhaustive && (baseline.Name == "" || baseline.TypeName != selected.TypeName || baseline.InitializedAt == nil) {
		known = false
	}
	at := position(node, true)
	selected.ScopeID, selected.VisibleFrom, selected.Ordered, selected.Stable = parent, at, true, false
	selected.CallableDeclaration = nil
	if known {
		selected.InitializedAt = &at
	} else {
		selected.InitializedAt = nil
		selected.TypeName = ""
	}
	b.add(selected)
}

// catch records the exception parameter only in its catch execution environment.
func (b *builder) catch(node *tsitter.Node, scope int) {
	name := variable(node.ChildByFieldName("name"))
	if name == nil {
		return
	}
	at := b.Snapshot.Scopes[scope-1].Start
	b.add(basetypes.LexicalBindingFact{Name: b.text(name), Kind: basetypes.LexicalVariable, ScopeID: scope, Declaration: position(name, false), VisibleFrom: at, InitializedAt: &at, TypeName: b.text(node.ChildByFieldName("type")), Stable: true})
}

// foreach evaluates the iterable before introducing iteration pattern variables.
func (b *builder) foreach(node *tsitter.Node, parent int) {
	body := node.ChildByFieldName("body")
	if body == nil {
		b.children(node, parent)
		return
	}
	var pattern *tsitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Equal(body) {
			continue
		}
		if i == 0 {
			b.visit(child, parent)
		} else {
			pattern = child
		}
	}
	own := b.scope(body, parent, basetypes.LexicalControl)
	b.iterationPattern(pattern, own)
	b.children(body, own)
	b.join(node, parent, []map[string]basetypes.LexicalBindingFact{b.versions(own)}, false)
}

// iterationPattern binds only variables inside the foreach pattern, excluding the iterable.
func (b *builder) iterationPattern(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	if variable(node) != nil {
		name := variable(node)
		declaration := position(name, false)
		if selected := b.lookup(b.text(name), "", name); selected.Binding.Declaration.Line > 0 {
			declaration = selected.Binding.Declaration
		}
		at := b.Snapshot.Scopes[scope-1].Start
		b.add(basetypes.LexicalBindingFact{Name: b.text(name), Kind: basetypes.LexicalVariable, ScopeID: scope, Declaration: declaration, VisibleFrom: at, InitializedAt: &at, Ordered: true, Stable: true})
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.iterationPattern(node.NamedChild(i), scope)
	}
}
