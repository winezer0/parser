package lexical

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestOrderedBindingPreservesDeclarationOrder checks delayed lookup against explicit visibility rules.
func TestOrderedBindingPreservesDeclarationOrder(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ordered bool
		state   string
		scope   int
	}{
		{"ordered capture uses outer declaration", true, basetypes.LexicalBound, 1},
		{"hoisted capture retains future local slot", false, basetypes.LexicalUnknown, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := snapshot()
			facts.Scopes = []basetypes.LexicalScopeFact{
				{ID: 1, Kind: basetypes.LexicalFile, Start: point(1, 1), End: point(20, 1)},
				{ID: 2, ParentID: 1, Kind: basetypes.LexicalBlock, Start: point(2, 1), End: point(18, 1)},
				{ID: 3, ParentID: 2, Kind: basetypes.LexicalFunction, Start: point(4, 1), End: point(6, 1), Deferred: true},
			}
			outer, local := point(1, 1), point(12, 1)
			facts.Bindings = []basetypes.LexicalBindingFact{
				{Name: "len", ScopeID: 1, Kind: basetypes.LexicalFunction, Declaration: outer, VisibleFrom: outer, InitializedAt: &outer, Stable: true},
				{Name: "len", ScopeID: 2, Kind: basetypes.LexicalVariable, Declaration: local, VisibleFrom: local, InitializedAt: &local},
			}
			wire, err := json.Marshal(map[string]bool{"ordered": tc.ordered})
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(wire, &facts.Bindings[1]))
			require.Equal(t, tc.ordered, facts.Bindings[1].Ordered)
			encoded, err := Encode(facts)
			require.NoError(t, err)
			if tc.ordered {
				require.Contains(t, encoded, `"ordered":true`)
			}
			decoded, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: encoded}})
			require.NoError(t, err)
			index, err := New(facts)
			require.NoError(t, err)
			got := index.Lookup("len", point(5, 1))
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.scope, got.Binding.ScopeID)
			require.True(t, got.Deferred)
			require.Equal(t, got, decoded.Lookup("len", point(5, 1)))
			require.Equal(t, basetypes.LexicalBound, index.Lookup("len", point(13, 1)).State)
			require.Equal(t, 2, index.Lookup("len", point(13, 1)).Binding.ScopeID)
		})
	}
}
