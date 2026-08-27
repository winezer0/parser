package pipeline

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestParseTreeConcurrentReleaseAndAcquireAfterClose(t *testing.T) {
	src := []byte("package main\nfunc Hello() {}\n")
	tree, err := prequery.ParseFile(src, golang.GetLanguage())
	require.NoError(t, err)
	pt := NewParseTree(tree, src, "go")
	pt.Acquire()

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pt.Release()
		}()
	}
	wg.Wait()
	require.Nil(t, pt.Tree())
	pt.Acquire()
	pt.Release()
	require.Nil(t, pt.Tree())
	require.False(t, pt.HasParseErrors())
}

func TestParseTreeOwnsSourceAndProtectsTreeAccess(t *testing.T) {
	src := []byte("package main\n")
	tree, err := prequery.ParseFile(src, golang.GetLanguage())
	require.NoError(t, err)
	pt := NewParseTree(tree, src, "go")

	src[0] = 'X'
	returned := pt.Source()
	returned[0] = 'Y'
	require.Equal(t, "package main\n", string(pt.Source()))
	require.NoError(t, pt.WithTree(func(tree *tsitter.Tree) error {
		require.NotNil(t, tree.RootNode())
		return nil
	}))
	pt.Release()
	require.Error(t, pt.WithTree(func(*tsitter.Tree) error { return nil }))
}
