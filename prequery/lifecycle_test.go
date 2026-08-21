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
