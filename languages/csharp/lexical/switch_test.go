package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestConstantSwitchExpression preserves outer declarations without inventing pattern slots.
func TestConstantSwitchExpression(t *testing.T) {
	source := "class C { Box F(int selector, Box left, Box right) => selector switch { 0 => left, _ => right }; }"
	snapshot := Build(parse(t, source), []byte(source))
	require.True(t, snapshot.Complete, snapshot.Diagnostics)
	index, err := shared.New(snapshot)
	require.NoError(t, err)
	for _, name := range []string{"left", "right"} {
		got := index.Lookup(name, basetypes.LexicalPosition{Line: 1, Column: strings.LastIndex(source, name) + 1})
		require.Equal(t, basetypes.LexicalBound, got.State)
		require.Equal(t, basetypes.LexicalParameter, got.Binding.Kind)
		require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, name) + 1}, got.Binding.Declaration)
	}
}
