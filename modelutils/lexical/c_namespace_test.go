package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestCNamespacePersistence isolates ordinary identifiers, tags, labels, and each member owner.
func TestCNamespacePersistence(t *testing.T) {
	b := NewBuilder(point(1, 1), point(30, 1))
	first := b.AddScope(1, basetypes.LexicalClass, point(10, 1), point(15, 1))
	second := b.AddScope(1, basetypes.LexicalClass, point(20, 1), point(25, 1))
	for i, tc := range []struct {
		namespace, kind string
		scope           int
		at              basetypes.LexicalPosition
	}{
		{"", basetypes.LexicalVariable, 1, point(2, 3)},
		{basetypes.LexicalNamespaceTag, basetypes.LexicalType, 1, point(3, 3)},
		{basetypes.LexicalNamespaceLabel, basetypes.LexicalLabel, 1, point(4, 3)},
		{basetypes.LexicalNamespaceMember, basetypes.LexicalField, first, point(11, 3)},
		{basetypes.LexicalNamespaceMember, basetypes.LexicalField, second, point(21, 3)},
	} {
		fact := basetypes.LexicalBindingFact{Name: "item", Namespace: tc.namespace, Kind: tc.kind, ScopeID: tc.scope, Declaration: tc.at, VisibleFrom: tc.at, InitializedAt: &tc.at, Stable: true}
		require.Equal(t, i, b.AddBinding(fact))
		require.Equal(t, i, b.AddBinding(fact), "builder identity includes namespace and owner")
	}
	b.Snapshot.NameWrites = []basetypes.LexicalNameWriteFact{{ScopeID: 1, At: point(5, 1), Wildcard: true}}
	wire, err := Encode(b.Snapshot)
	require.NoError(t, err)
	index, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: wire}})
	require.NoError(t, err)
	for _, tc := range []struct {
		namespace string
		at, want  basetypes.LexicalPosition
	}{
		{"", point(8, 1), point(2, 3)},
		{basetypes.LexicalNamespaceTag, point(8, 1), point(3, 3)},
		{basetypes.LexicalNamespaceLabel, point(8, 1), point(4, 3)},
		{basetypes.LexicalNamespaceMember, point(12, 1), point(11, 3)},
		{basetypes.LexicalNamespaceMember, point(22, 1), point(21, 3)},
	} {
		selected := index.LookupNamespace("item", tc.namespace, tc.at)
		require.Equal(t, basetypes.LexicalBound, selected.State)
		require.Equal(t, tc.want, selected.Binding.Declaration)
	}
	require.Equal(t, basetypes.LexicalUnknown, index.Lookup("missing", point(8, 1)).State)
	for _, namespace := range []string{basetypes.LexicalNamespaceTag, basetypes.LexicalNamespaceLabel, basetypes.LexicalNamespaceMember} {
		require.Equal(t, basetypes.LexicalAbsent, index.LookupNamespace("missing", namespace, point(8, 1)).State)
	}
	require.Equal(t, basetypes.LexicalAbsent, index.LookupNamespace("item", basetypes.LexicalNamespaceMember, point(18, 1)).State)
}
