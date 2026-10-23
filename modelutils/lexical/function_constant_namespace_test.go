package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestFunctionConstantNamespaceIsolation keeps callable and constant names independent from variables and types.
func TestFunctionConstantNamespaceIsolation(t *testing.T) {
	b := NewBuilder(point(1, 1), point(20, 1))
	spaces := []string{basetypes.LexicalNamespaceValue, basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceFunction, basetypes.LexicalNamespaceConstant}
	for i, namespace := range spaces {
		at := point(2+i, 3)
		fact := basetypes.LexicalBindingFact{Name: "same", Namespace: namespace, ScopeID: 1, Kind: basetypes.LexicalConstant, Declaration: at, VisibleFrom: point(1, 1), InitializedAt: &at, Stable: true}
		require.Equal(t, i, b.AddBinding(fact))
		require.Equal(t, i, b.AddBinding(fact))
	}
	b.Snapshot.NameWrites = []basetypes.LexicalNameWriteFact{{ScopeID: 1, Namespace: basetypes.LexicalNamespaceValue, At: point(6, 1), Wildcard: true}}
	wire, err := Encode(b.Snapshot)
	require.NoError(t, err)
	index, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: wire}})
	require.NoError(t, err)
	for i, namespace := range spaces {
		selected := index.LookupNamespace("same", namespace, point(8, 1))
		require.Equal(t, basetypes.LexicalBound, selected.State)
		require.Equal(t, point(2+i, 3), selected.Binding.Declaration)
	}
	require.Equal(t, basetypes.LexicalAbsent, index.LookupNamespace("missing", basetypes.LexicalNamespaceFunction, point(8, 1)).State)
	require.Equal(t, basetypes.LexicalAbsent, index.LookupNamespace("missing", basetypes.LexicalNamespaceConstant, point(8, 1)).State)
	require.Equal(t, basetypes.LexicalUnknown, index.LookupNamespace("missing", basetypes.LexicalNamespaceValue, point(8, 1)).State)
}
