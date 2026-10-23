package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestAdditionalDeclarationsDetachAtEveryBoundary preserves overloaded declaration identities.
func TestAdditionalDeclarationsDetachAtEveryBoundary(t *testing.T) {
	facts := snapshot()
	facts.Bindings[0].ScopeID = 1
	facts.Bindings[0].Kind = basetypes.LexicalFunction
	facts.Bindings[0].AdditionalDeclarations = []basetypes.LexicalPosition{point(4, 2), point(9, 3)}
	index, err := New(facts)
	require.NoError(t, err)
	wire, err := Encode(facts)
	require.NoError(t, err)
	decoded, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: wire}})
	require.NoError(t, err)
	expected := []basetypes.LexicalPosition{point(4, 2), point(9, 3)}
	facts.Bindings[0].AdditionalDeclarations[0] = point(19, 1)
	for _, query := range []*Index{index, decoded} {
		got := query.Lookup("len", point(5, 1))
		require.Equal(t, expected, got.Binding.AdditionalDeclarations)
		got.Binding.AdditionalDeclarations[0] = point(18, 1)
		bindings, complete := query.FileBindings()
		require.True(t, complete)
		require.Equal(t, expected, bindings[0].AdditionalDeclarations)
		bindings[0].AdditionalDeclarations[1] = point(18, 2)
		require.Equal(t, expected, query.Lookup("len", point(5, 1)).Binding.AdditionalDeclarations)
	}
}

// TestImplicitDeclarationRequiresUnknownSourcePosition rejects invented source identities.
func TestImplicitDeclarationRequiresUnknownSourcePosition(t *testing.T) {
	for _, tc := range []struct {
		name       string
		implicit   bool
		at         basetypes.LexicalPosition
		additional []basetypes.LexicalPosition
		valid      bool
	}{
		{"implicit name", true, point(0, 0), nil, true},
		{"explicit name", false, point(3, 1), nil, true},
		{"explicit without source", false, point(0, 0), nil, false},
		{"implicit invented anchor", true, point(3, 1), nil, false},
		{"implicit partial anchor", true, point(0, 1), nil, false},
		{"implicit overload", true, point(0, 0), []basetypes.LexicalPosition{point(4, 1)}, false},
		{"unknown overload", false, point(3, 1), []basetypes.LexicalPosition{point(0, 0)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := snapshot()
			binding := &facts.Bindings[0]
			binding.Implicit, binding.Declaration = tc.implicit, tc.at
			binding.AdditionalDeclarations = tc.additional
			binding.InitializedAt = nil
			index, err := New(facts)
			if !tc.valid {
				require.Error(t, err)
				_, err = Encode(facts)
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			got := index.Lookup("len", point(5, 1))
			require.Equal(t, basetypes.LexicalUnknown, got.State)
			require.Equal(t, "len", got.Binding.Name)
			require.Equal(t, tc.at, got.Binding.Declaration)
			require.Equal(t, tc.implicit, got.Binding.Implicit)
		})
	}
}
