package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestMemberEnvironments isolates signature parameters, accessors and implicit values.
func TestMemberEnvironments(t *testing.T) {
	for _, tc := range []struct {
		name, source, query, kind, typeName string
		implicit                            bool
	}{
		{"property", "class C { Box P { get; set; } void F() { Use(P); } }", "P", basetypes.LexicalField, "Box", false},
		{"setter value", "class C { Box P { set { Use(value); } } }", "value", basetypes.LexicalParameter, "Box", true},
		{"init value", "class C { Box P { init { Use(value); } } }", "value", basetypes.LexicalParameter, "Box", true},
		{"getter outer field", "class C { Box value; Box P { get { Use(value); return value; } } }", "value", basetypes.LexicalField, "Box", false},
		{"indexer parameter", "class C { Box this[int x] { get { Use(x); return null; } } }", "x", basetypes.LexicalParameter, "int", false},
		{"indexer expression", "class C { Box this[int x] => Use(x); }", "x", basetypes.LexicalParameter, "int", false},
		{"event value", "class C { event Handler E { add { Use(value); } remove {} } }", "value", basetypes.LexicalParameter, "Handler", true},
		{"event field", "class C { event Handler E; void F() { Use(E); } }", "E", basetypes.LexicalField, "Handler", false},
		{"enum member", "enum E { First, Second = Use(First) }", "First", basetypes.LexicalConstant, "", false},
		{"delegate", "delegate void D(int x); class C { void F() { Use(D); } }", "D", basetypes.LexicalType, "D", false},
		{"record member", "record C { Box P { get; set; } void F() { Use(P); } }", "P", basetypes.LexicalField, "Box", false},
		{"params parameter", "class C { void F(int first, params Box[] rest) { Use(rest); } }", "rest", basetypes.LexicalParameter, "Box[]", false},
		{"params indexer", "class C { Box this[params Box[] rest] => Use(rest); }", "rest", basetypes.LexicalParameter, "Box[]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			got := index.Lookup(tc.query, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "Use") + 1})
			require.Equal(t, basetypes.LexicalBound, got.State)
			require.Equal(t, tc.kind, got.Binding.Kind)
			require.Equal(t, tc.typeName, got.Binding.TypeName)
			require.Equal(t, tc.implicit, got.Binding.Implicit)
		})
	}
}
