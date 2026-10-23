package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestOutVariableQueries separates argument evaluation from successful call completion.
func TestOutVariableQueries(t *testing.T) {
	for _, tc := range []struct {
		name, body, marker, state, typeName string
		complete                            bool
	}{
		{"before call", "Use(x); Get(out Box x);", "Use", basetypes.LexicalUninitialized, "Box", true},
		{"during call", "Get(out Box x, Use(x));", "Use", basetypes.LexicalUninitialized, "Box", true},
		{"after call", "Get(out Box x); Use(x);", "Use", basetypes.LexicalBound, "Box", true},
		{"inferred type unknown", "Get(out var x); Use(x);", "Use", basetypes.LexicalBound, "", true},
		{"initializer call", "var ok = Get(out Box x); Use(x);", "Use", basetypes.LexicalBound, "Box", true},
		{"conditional declaration", "if (Get(out var x)) { Use(x); }", "Use", basetypes.LexicalUnknown, "", false},
		{"deconstruction", "(var x, var y) = Pair(); Use(x);", "Use", basetypes.LexicalUnknown, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "class C { void F() { " + tc.body + " } }"
			snapshot := Build(parse(t, source), []byte(source))
			require.Equal(t, tc.complete, snapshot.Complete, snapshot.Diagnostics)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			got := index.Lookup("x", basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, tc.marker) + 1})
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.typeName, got.Binding.TypeName)
		})
	}
}
