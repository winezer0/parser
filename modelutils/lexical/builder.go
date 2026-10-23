package lexical

import "github.com/winezer0/parser/basetypes"

// nameKey separates spelling from the producer's explicit lookup namespace.
type nameKey struct {
	name      string
	namespace string
}

// Builder constructs file-local facts with one slot per name, namespace, and scope.
type Builder struct {
	Snapshot *basetypes.LexicalSnapshot
	names    map[int]map[nameKey]int
}

// NewBuilder creates the unique root scope of a complete file snapshot.
func NewBuilder(start, end basetypes.LexicalPosition) *Builder {
	return &Builder{Snapshot: &basetypes.LexicalSnapshot{Version: basetypes.LexicalVersion, Complete: true, Scopes: []basetypes.LexicalScopeFact{{ID: 1, Kind: basetypes.LexicalFile, Start: start, End: end}}}, names: make(map[int]map[nameKey]int)}
}

// AddScope adds a syntactic scope and returns its file-local identity.
func (b *Builder) AddScope(parent int, kind string, start, end basetypes.LexicalPosition) int {
	id := len(b.Snapshot.Scopes) + 1
	b.Snapshot.Scopes = append(b.Snapshot.Scopes, basetypes.LexicalScopeFact{ID: id, ParentID: parent, Kind: kind, Start: start, End: end})
	return id
}

// AddBinding keeps the first slot declaration and returns its stable builder index.
func (b *Builder) AddBinding(binding basetypes.LexicalBindingFact) int {
	if b.names[binding.ScopeID] == nil {
		b.names[binding.ScopeID] = make(map[nameKey]int)
	}
	key := nameKey{name: binding.Name, namespace: binding.Namespace}
	if index, exists := b.names[binding.ScopeID][key]; exists {
		return index
	}
	index := len(b.Snapshot.Bindings)
	b.names[binding.ScopeID][key] = index
	b.Snapshot.Bindings = append(b.Snapshot.Bindings, binding)
	return index
}

// Binding returns the slot index when a scope already declares the name.
func (b *Builder) Binding(scope int, name string) (int, bool) {
	return b.BindingNamespace(scope, name, "")
}

// BindingNamespace returns the slot in exactly the requested namespace.
func (b *Builder) BindingNamespace(scope int, name, namespace string) (int, bool) {
	index, exists := b.names[scope][nameKey{name: name, namespace: namespace}]
	return index, exists
}

// AddEvent appends a write or control-flow fact and invalidates stable-value assumptions.
func (b *Builder) AddEvent(index int, event basetypes.LexicalBindingEvent) {
	binding := &b.Snapshot.Bindings[index]
	binding.Events = append(binding.Events, event)
	binding.Stable = false
}

// Incomplete records a syntax or dynamic-semantics diagnostic without inventing absence.
func (b *Builder) Incomplete(message string) {
	b.Snapshot.Complete = false
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, message)
}
