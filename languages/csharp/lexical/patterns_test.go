package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestDeclarationPatternPaths checks occupancy separately from definite assignment.
func TestDeclarationPatternPaths(t *testing.T) {
	for _, tc := range []struct{ source, marker, state string }{
		{"class C { void F(object o) { if (o is Box x) { Use(x); } } }", "Use", basetypes.LexicalBound},
		{"class C { void F(object o) { if (o is Box x && Check(x)) { } } }", "Check", basetypes.LexicalBound},
		{"class C { void F(object o) { if (o is Box x) {} else { Use(x); } } }", "Use", basetypes.LexicalUninitialized},
		{"class C { void F(object o) { if (o is Box x) {} Use(x); } }", "Use", basetypes.LexicalUnknown},
		{"class C { void F(object o) { Use(x); if (o is Box x) {} } }", "Use", basetypes.LexicalUninitialized},
	} {
		t.Run(tc.source, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			got := index.Lookup("x", basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, tc.marker) + 1})
			require.Equal(t, tc.state, got.State)
			require.Equal(t, "Box", got.Binding.TypeName)
			require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "Box x") + 5}, got.Binding.Declaration)
		})
	}
}
