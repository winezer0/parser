package tsitter_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestParserLanguageAndCloseLifecycle(t *testing.T) {
	p := tsitter.NewParser()
	require.NoError(t, p.SetLanguage(golang.GetLanguage()))
	p.Close()
	require.Error(t, p.SetLanguage(golang.GetLanguage()))
	_, err := p.ParseCtx(context.Background(), nil, []byte("package main"))
	require.Error(t, err)
}

func TestClosedTreeAndZeroNodeAreSafe(t *testing.T) {
	p := tsitter.NewParser()
	require.NoError(t, p.SetLanguage(golang.GetLanguage()))
	tree, err := p.ParseCtx(context.Background(), nil, []byte("package main\n"))
	require.NoError(t, err)
	root := tree.RootNode()
	require.NotNil(t, root)
	tree.Close()
	require.Nil(t, tree.Inner())
	require.Nil(t, tree.RootNode())

	var zero tsitter.Node
	require.Empty(t, zero.Type())
	require.Empty(t, zero.Content(nil))
	require.Zero(t, zero.ChildCount())
	require.Nil(t, zero.Child(0))
	require.False(t, zero.HasError())
	p.Close()
}

func TestQueryRejectsNilLanguage(t *testing.T) {
	_, err := tsitter.NewQuery([]byte("(identifier) @name"), nil)
	require.Error(t, err)
}
