package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestLocalDeclarationOrderSelectsWriteSlots proves the binding before and after a branch-local declaration.
func TestLocalDeclarationOrderSelectsWriteSlots(t *testing.T) {
	const source = "fun caller() {\nvar p = original\nif (flag) {\np = next\nval p = local\np()\n} else { p = next }\np()\n}\n"
	index, err := shared.New(buildTestFacts(t, source, "caller.kt"))
	require.NoError(t, err)
	for _, tc := range []struct {
		name        string
		line        int
		declaration basetypes.LexicalPosition
	}{
		{"write before declaration selects outer", 4, basetypes.LexicalPosition{Line: 2, Column: 5}},
		{"read after declaration selects inner", 6, basetypes.LexicalPosition{Line: 5, Column: 5}},
		{"read after branch selects outer", 8, basetypes.LexicalPosition{Line: 2, Column: 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := index.Lookup("p", basetypes.LexicalPosition{Line: tc.line, Column: 1})
			require.Equal(t, basetypes.LexicalBound, got.State)
			require.Equal(t, basetypes.LexicalVariable, got.Binding.Kind)
			require.Equal(t, "p", got.Binding.Name)
			require.Equal(t, tc.declaration, got.Binding.Declaration)
			require.False(t, got.Deferred)
			require.False(t, got.Dynamic)
		})
	}
}
