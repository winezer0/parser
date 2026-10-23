package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestMixedCallableSlotsNeverDependOnDeclarationOrder preserves unresolved value/function competition.
func TestMixedCallableSlotsNeverDependOnDeclarationOrder(t *testing.T) {
	for _, source := range []string{
		"val run: () -> Unit = callback\nfun run(value: Int = 0) {}\nfun caller() { run() }",
		"fun run(value: Int = 0) {}\nval run: () -> Unit = callback\nfun caller() { run() }",
	} {
		index, err := shared.New(buildTestFacts(t, source, "caller.kt"))
		require.NoError(t, err)
		got := index.Lookup("run", callPosition(source))
		require.Equal(t, basetypes.LexicalUnknown, got.State)
		require.Equal(t, basetypes.LexicalUnknown, got.Binding.Kind)
		require.Equal(t, "run", got.Binding.Name)
		require.False(t, got.Binding.Stable)
	}
}

// TestPropertyInitializerState separates forward visibility from completed initialization.
func TestPropertyInitializerState(t *testing.T) {
	for _, tc := range []struct {
		name        string
		source      string
		declaration basetypes.LexicalPosition
	}{
		{"file", "val run = run()", basetypes.LexicalPosition{Line: 1, Column: 5}},
		{"member", "class Box {\nval run = run()\n}", basetypes.LexicalPosition{Line: 2, Column: 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := shared.New(buildTestFacts(t, tc.source, "caller.kt"))
			require.NoError(t, err)
			got := index.Lookup("run", callPosition(tc.source))
			require.Equal(t, basetypes.LexicalUninitialized, got.State)
			require.Equal(t, tc.declaration, got.Binding.Declaration)
			require.False(t, got.Dynamic)
			require.False(t, got.Deferred)
		})
	}
}

// TestObjectLiteralMembersDoNotEscape preserves the anonymous object's declaration environment.
func TestObjectLiteralMembersDoNotEscape(t *testing.T) {
	const source = "val value = object {\nfun run() {}\n}\nfun caller() { run() }"
	index, err := shared.New(buildTestFacts(t, source, "caller.kt"))
	require.NoError(t, err)
	got := index.Lookup("run", callPosition(source))
	require.Equal(t, basetypes.LexicalAbsent, got.State)
	require.Equal(t, basetypes.LexicalBindingFact{}, got.Binding)
	require.False(t, got.Dynamic)
}
