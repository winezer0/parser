package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestCallableDeclarationIdentity validates and isolates persisted callable positions.
func TestCallableDeclarationIdentity(t *testing.T) {
	facts := namespaceFacts()
	at := point(4, 7)
	facts.Bindings[0].CallableDeclaration = &at
	wire, err := Encode(facts)
	require.NoError(t, err)
	index, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: wire}})
	require.NoError(t, err)
	binding := facts.Bindings[0]
	selected := index.LookupNamespace(binding.Name, binding.Namespace, point(8, 1))
	require.Equal(t, &at, selected.Binding.CallableDeclaration)
	selected.Binding.CallableDeclaration.Column = 999
	require.Equal(t, &at, index.LookupNamespace(binding.Name, binding.Namespace, point(8, 1)).Binding.CallableDeclaration)
	for _, invalid := range []basetypes.LexicalPosition{{}, {Line: 4}, {Column: 7}} {
		facts.Bindings[0].CallableDeclaration = &invalid
		_, err := Encode(facts)
		require.Error(t, err)
	}
}

// TestCallableWriteEvents selects current callable identity and clears stale assignments.
func TestCallableWriteEvents(t *testing.T) {
	initialized := point(2, 1)
	binding := basetypes.LexicalBindingFact{Name: "action", ScopeID: 1, Kind: basetypes.LexicalVariable,
		Declaration: initialized, VisibleFrom: initialized, InitializedAt: &initialized,
		Events: []basetypes.LexicalBindingEvent{
			{At: point(3, 9), State: basetypes.LexicalBound, CallableDeclaration: point(3, 3)},
			{At: point(5, 9), State: basetypes.LexicalBound},
			{At: point(7, 9), State: basetypes.LexicalBound, CallableDeclaration: point(7, 3)},
			{At: point(9, 9), State: basetypes.LexicalUnknown},
		}}
	for _, test := range []struct {
		name        string
		at          basetypes.LexicalPosition
		declaration *basetypes.LexicalPosition
		delayed     bool
		state       string
	}{
		{"before", point(2, 8), nil, false, basetypes.LexicalBound},
		{"first", point(4, 1), &basetypes.LexicalPosition{Line: 3, Column: 3}, false, basetypes.LexicalBound},
		{"overwritten", point(6, 1), nil, false, basetypes.LexicalBound},
		{"reassigned", point(8, 1), &basetypes.LexicalPosition{Line: 7, Column: 3}, false, basetypes.LexicalBound},
		{"join", point(10, 1), nil, false, basetypes.LexicalUnknown},
		{"delayed mutable", point(8, 1), nil, true, basetypes.LexicalUnknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := bindingState(binding, test.at, test.delayed)
			require.Equal(t, test.state, got.State)
			require.Equal(t, test.declaration, got.Binding.CallableDeclaration)
			if got.Binding.CallableDeclaration != nil {
				got.Binding.CallableDeclaration.Column = 999
				require.Equal(t, test.declaration, bindingState(binding, test.at, test.delayed).Binding.CallableDeclaration)
			}
		})
	}
}

// TestCallableEventValidation rejects partial positions and unknown-state callable claims.
func TestCallableEventValidation(t *testing.T) {
	for _, event := range []basetypes.LexicalBindingEvent{
		{At: point(4, 9), State: basetypes.LexicalBound, WriteTarget: basetypes.LexicalPosition{Line: 4}},
		{At: point(4, 9), State: basetypes.LexicalBound, WriteTarget: basetypes.LexicalPosition{Column: 3}},
		{At: point(4, 9), State: basetypes.LexicalBound, CallableDeclaration: basetypes.LexicalPosition{Line: 4}},
		{At: point(4, 9), State: basetypes.LexicalBound, CallableDeclaration: basetypes.LexicalPosition{Column: 3}},
		{At: point(4, 9), State: basetypes.LexicalUnknown, CallableDeclaration: point(4, 3)},
	} {
		facts := namespaceFacts()
		facts.Bindings[0].Events = []basetypes.LexicalBindingEvent{event}
		_, err := New(facts)
		require.Error(t, err)
	}
}
