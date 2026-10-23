package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestDetachedFactViews prevents structural evidence consumers from changing later name queries.
func TestDetachedFactViews(t *testing.T) {
	facts := snapshot()
	index, err := New(facts)
	require.NoError(t, err)
	bindings, complete := index.BindingFacts()
	require.True(t, complete)
	require.Equal(t, facts.Bindings, bindings)
	bindings[0].Name = "changed"
	bindings[0].InitializedAt.Line = 19
	got := index.Lookup("len", point(7, 1))
	require.Equal(t, basetypes.LexicalBound, got.State)
	require.Equal(t, "len", got.Binding.Name)
	require.Equal(t, point(3, 1), *got.Binding.InitializedAt)
	var missing *Index
	bindings, complete = missing.BindingFacts()
	require.Nil(t, bindings)
	require.False(t, complete)
}
