package prequery

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestPreparedQueryCloseConcurrentWithUse(t *testing.T) {
	src := []byte("package main\nfunc Hello() {}\n")
	tree, err := ParseFile(src, golang.GetLanguage())
	require.NoError(t, err)
	defer tree.Close()

	pq, err := NewPreparedQuery("(function_declaration name: (identifier) @name)", golang.GetLanguage())
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = RunPrepared(pq, tree.RootNode(), src)
				EachMatch(pq, tree.RootNode(), src, func(QueryResult) {})
			}
		}()
	}
	pq.Close()
	wg.Wait()
	require.Empty(t, RunPrepared(pq, tree.RootNode(), src))
	EachMatch(pq, tree.RootNode(), src, nil)
}

func TestPreparedQueryAndEachMatchAPI(t *testing.T) {
	src := []byte("package main\nfunc Hello() {}\n")
	tree, err := ParseFile(src, golang.GetLanguage())
	require.NoError(t, err)
	defer tree.Close()
	root := tree.RootNode()

	pq, err := NewPreparedQuery("(function_declaration name: (identifier) @name)", golang.GetLanguage())
	require.NoError(t, err)
	require.Equal(t, "Hello", NodeText(root.NamedChild(1).ChildByFieldName("name"), src))
	seen := 0
	EachMatch(pq, root, src, func(result QueryResult) {
		seen++
		require.Equal(t, "Hello", result.Captures["name"].Text)
	})
	require.Equal(t, 1, seen)
	require.NotEmpty(t, RunPrepared(pq, root, src))
	pq.Close()
	require.Empty(t, RunPrepared(pq, root, src))
	require.Panics(t, func() { MustPreparedQuery("(not_a_real_node)", golang.GetLanguage()) })
	_, err = NewPreparedQuery("(not_a_real_node)", golang.GetLanguage())
	require.Error(t, err)
	EachMatch(nil, root, src, func(QueryResult) { t.Fatal("nil query callback invoked") })
}
