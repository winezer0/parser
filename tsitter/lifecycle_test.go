package tsitter_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	ts "github.com/tree-sitter/go-tree-sitter"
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

func TestControlledNativeAccessHonorsClose(t *testing.T) {
	p := tsitter.NewParser()
	require.NoError(t, p.SetLanguage(golang.GetLanguage()))
	tree, err := p.ParseCtx(context.Background(), nil, []byte("package main\n"))
	require.NoError(t, err)
	require.NoError(t, tree.WithRootNode(func(root *tsitter.Node) error {
		require.Equal(t, "source_file", root.Type())
		return nil
	}))
	tree.Close()
	require.Error(t, tree.WithRootNode(func(*tsitter.Node) error { return nil }))

	query, err := tsitter.NewQuery([]byte("(package_clause) @package"), golang.GetLanguage())
	require.NoError(t, err)
	require.NotEmpty(t, query.CaptureNames())
	require.NoError(t, query.WithInner(func(native *ts.Query) error {
		require.NotNil(t, native)
		return nil
	}))
	query.Close()
	require.Error(t, query.WithInner(func(*ts.Query) error { return nil }))
	p.Close()
}

func TestNodeWrapperMethods(t *testing.T) {
	p := tsitter.NewParser()
	require.NoError(t, p.SetLanguage(golang.GetLanguage()))
	tree, err := p.ParseCtx(context.Background(), nil, []byte("package main\nfunc hello() {}\n"))
	require.NoError(t, err)
	defer tree.Close()
	defer p.Close()

	root := tree.RootNode()
	require.NotNil(t, root)
	require.NotNil(t, root.Inner())
	require.NotEmpty(t, root.String())
	require.NotZero(t, root.Id())
	require.True(t, root.Equal(root))
	require.Nil(t, root.Parent())
	require.Nil(t, root.NextSibling())
	require.Nil(t, root.PrevSibling())
	require.Nil(t, root.Child(-1))
	require.Nil(t, root.NamedChild(-1))
	require.Empty(t, root.FieldNameForChild(-1))
	require.Nil(t, root.ChildByFieldName("missing"))

	for i := 0; i < int(root.ChildCount()); i++ {
		child := root.Child(i)
		require.NotNil(t, child)
		_ = child.Type()
		_ = child.Content([]byte("package main\nfunc hello() {}\n"))
		_ = child.StartPoint()
		_ = child.EndPoint()
		_ = child.StartByte()
		_ = child.EndByte()
		_ = child.NamedChildCount()
		_ = child.IsNamed()
		_ = child.IsMissing()
		_ = child.IsError()
		_ = child.HasError()
		_ = child.ChildByFieldName("name")
		_ = child.NextSibling()
		_ = child.PrevSibling()
		_ = child.NextNamedSibling()
		_ = child.PrevNamedSibling()
		for j := 0; j < int(child.ChildCount()); j++ {
			_ = child.FieldNameForChild(j)
		}
	}
	native := root.Inner()
	wrapped := tsitter.WrapNode(*native)
	require.True(t, wrapped.Equal(root))
	wrapped.SetInner(*native)
	require.NotNil(t, root.WrapVal(*native))
}

func TestNilNativeWrappersAreSafe(t *testing.T) {
	var node *tsitter.Node
	_ = node.WrapVal(ts.Node{})
	_ = node.Inner()
	_ = node.Type()
	_ = node.Content(nil)
	_ = node.StartPoint()
	_ = node.EndPoint()
	_ = node.StartByte()
	_ = node.EndByte()
	_ = node.ChildCount()
	_ = node.NamedChildCount()
	_ = node.Child(0)
	_ = node.NamedChild(0)
	_ = node.ChildByFieldName("name")
	_ = node.FieldNameForChild(0)
	_ = node.Parent()
	_ = node.NextSibling()
	_ = node.PrevSibling()
	_ = node.NextNamedSibling()
	_ = node.PrevNamedSibling()
	_ = node.IsNamed()
	_ = node.IsMissing()
	_ = node.IsError()
	_ = node.HasError()
	_ = node.String()
	_ = node.Id()
	_ = node.Equal(nil)

	var tree *tsitter.Tree
	_ = tree.Inner()
	_ = tree.RootNode()
	tree.Close()
	require.Error(t, tree.WithRootNode(nil))
	wrappedTree := tsitter.WrapTree(nil)
	require.Nil(t, wrappedTree.Inner())
	require.Nil(t, wrappedTree.RootNode())

	var query *tsitter.Query
	_ = query.Inner()
	_ = query.CaptureNames()
	_ = query.CaptureNameForId(0)
	query.Close()
	require.Error(t, query.WithInner(nil))

	parser := tsitter.NewParser()
	parser.Reset()
	parser.Close()
	parser.Close()
}
