package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestNestedLambdaParameter captures the outer lambda slot independently of deferred locals.
func TestNestedLambdaParameter(t *testing.T) {
	source := "class C { void F() { System.Func<string, System.Action> nested = own => () => Sink(own); } }"
	snapshot := Build(parse(t, source), []byte(source))
	require.True(t, snapshot.Complete, snapshot.Diagnostics)
	index, err := shared.New(snapshot)
	require.NoError(t, err)
	got := index.Lookup("own", basetypes.LexicalPosition{Line: 1, Column: strings.LastIndex(source, "own") + 1})
	require.Equal(t, basetypes.LexicalBound, got.State)
	require.Equal(t, basetypes.LexicalParameter, got.Binding.Kind)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "own") + 1}, got.Binding.Declaration)
}
