package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestAssignmentQueries distinguishes direct writes, branch joins and deferred captures.
func TestAssignmentQueries(t *testing.T) {
	for _, tc := range []struct{ name, body, state string }{
		{"direct initialization", "int x; x = 1; Use(x);", basetypes.LexicalBound},
		{"parameter initialization", "int x; x = input; Use(x);", basetypes.LexicalBound},
		{"initializer read", "int x; x = Read(x);", basetypes.LexicalUninitialized},
		{"conditional write", "int x; if (flag) x = 1; Use(x);", basetypes.LexicalUnknown},
		{"loop write", "int x; while (flag) x = 1; Use(x);", basetypes.LexicalUnknown},
		{"deferred lambda write", "int x; System.Action f = () => { x = 1; }; Use(x);", basetypes.LexicalUnknown},
		{"deferred function write", "int x; void G() { x = 1; } Use(x);", basetypes.LexicalUnknown},
		{"predeclaration write", "x = 1; int x; Use(x);", basetypes.LexicalUnknown},
		{"compound initialization", "int x; x += 1; Use(x);", basetypes.LexicalUnknown},
		{"member write", "int x; box.Value = 1; Use(x);", basetypes.LexicalUninitialized},
		{"nested slot isolation", "int x; { int x; x = 1; } Use(x);", basetypes.LexicalUninitialized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "class C { void F() { " + tc.body + " } }"
			snapshot := Build(parse(t, source), []byte(source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			marker := "Use"
			if tc.name == "initializer read" {
				marker = "Read"
			}
			got := index.Lookup("x", basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, marker) + 1})
			require.Equal(t, tc.state, got.State)
			require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "int x") + 5}, got.Binding.Declaration)
		})
	}
}

// TestOutParameterAssignment initializes only the selected parameter slot.
func TestOutParameterAssignment(t *testing.T) {
	source := "class C { void F(out int x) { x = 1; Use(x); } }"
	index, err := shared.New(Build(parse(t, source), []byte(source)))
	require.NoError(t, err)
	got := index.Lookup("x", basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "Use") + 1})
	require.Equal(t, basetypes.LexicalBound, got.State)
	require.Equal(t, basetypes.LexicalParameter, got.Binding.Kind)
}
