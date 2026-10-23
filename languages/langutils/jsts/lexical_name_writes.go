package jsts

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// lookupParent follows the same explicit name chain used by the shared query.
func (b *lexicalBuilder) lookupParent(scope int) int {
	fact := b.Snapshot.Scopes[scope-1]
	if fact.LookupParentID != nil {
		return *fact.LookupParentID
	}
	return fact.ParentID
}

// externalWrite preserves ambient mutation evidence without fabricating a source declaration.
func (b *lexicalBuilder) externalWrite(name string, node *sitter.Node, state lexicalWalk, deferred bool) {
	at := lexicalPosition(node, true)
	if node.Type() == "for_in_statement" || node.Type() == "for_of_statement" {
		at = lexicalPosition(node.ChildByFieldName("body"), false)
	}
	b.Snapshot.NameWrites = append(b.Snapshot.NameWrites, basetypes.LexicalNameWriteFact{
		Name: name, Wildcard: name == "", ScopeID: state.scope, At: at, Deferred: deferred, EffectiveFrom: state.phaseStart,
	})
}

// assignmentEvent avoids treating class element source order as execution order.
func (b *lexicalBuilder) assignmentEvent(index int, node *sitter.Node, state lexicalWalk) {
	if state.phaseStart == nil {
		b.event(index, node, basetypes.LexicalVariable, state)
		return
	}
	b.AddEvent(index, basetypes.LexicalBindingEvent{At: *state.phaseStart, State: basetypes.LexicalUnknown})
	b.AddEvent(index, basetypes.LexicalBindingEvent{At: lexicalPosition(node, true), State: basetypes.LexicalUnknown, Kind: basetypes.LexicalVariable})
}

// globalMemberWrite recognizes unshadowed globalThis writes, using a wildcard for dynamic keys.
func (b *lexicalBuilder) globalMemberWrite(left, node *sitter.Node, state lexicalWalk) {
	for _, target := range patternTargets(left) {
		b.globalMemberTargetWrite(target, node, state)
	}
}

// globalMemberTargetWrite records one selected property target after pattern classification.
func (b *lexicalBuilder) globalMemberTargetWrite(left, node *sitter.Node, state lexicalWalk) {
	objects := patternTargets(left.ChildByFieldName("object"))
	if len(objects) != 1 || objects[0].Type() != "identifier" || objects[0].Content(b.src) != "globalThis" {
		return
	}
	deferred := false
	for scope := state.scope; scope != 0; scope = b.lookupParent(scope) {
		if _, exists := b.Binding(scope, "globalThis"); exists {
			return
		}
		deferred = deferred || b.Snapshot.Scopes[scope-1].Deferred
	}
	property := left.ChildByFieldName("property")
	if property != nil {
		b.globalWrite(property.Content(b.src), node, state, deferred)
		return
	}
	index := left.ChildByFieldName("index")
	if index == nil {
		return
	}
	name := ""
	if index.Type() == "string" {
		text := index.Content(b.src)
		if len(text) >= 2 && !strings.Contains(text, "\\") {
			name = text[1 : len(text)-1]
		}
	}
	b.globalWrite(name, node, state, deferred)
}

// globalWrite invalidates script object bindings while preserving lexical and module bindings.
func (b *lexicalBuilder) globalWrite(name string, node *sitter.Node, state lexicalWalk, deferred bool) {
	b.externalWrite(name, node, state, deferred)
	if b.Snapshot.Mode == basetypes.LexicalModuleMode {
		return
	}
	for candidate, index := range b.globalSlots {
		if name == "" || candidate == name {
			b.bindingWrite(index, node, state, deferred)
		}
	}
}

// bindingWrite shares captured and immediate mutation rules for source slots.
func (b *lexicalBuilder) bindingWrite(index int, node *sitter.Node, state lexicalWalk, deferred bool) {
	if deferred {
		b.captured[index] = true
		scope := b.Snapshot.Bindings[index].ScopeID
		b.AddEvent(index, basetypes.LexicalBindingEvent{At: b.Snapshot.Scopes[scope-1].Start, State: basetypes.LexicalUnknown})
		return
	}
	b.Snapshot.Bindings[index].Stable = false
	b.assignmentEvent(index, node, state)
}
