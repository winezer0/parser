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
