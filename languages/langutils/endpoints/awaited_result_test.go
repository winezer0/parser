package endpoints

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/javascript"
	"github.com/winezer0/parser/tsitter/python"
	"github.com/winezer0/parser/tsitter/typescript"
)

// TestCallResultAwaited checks both native grammars and excludes nested computations.
func TestCallResultAwaited(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	source, err := os.ReadFile(filepath.Join(filepath.Dir(file), "../../../../vulndemo/others/full-value-flow/external-http/async-boundary/await-results.js"))
	require.NoError(t, err)
	require.False(t, CallResultAwaited(nil))
	for name, language := range map[string]*tsitter.Language{"javascript": javascript.GetLanguage(), "typescript": typescript.GetLanguage()} {
		t.Run(name, func(t *testing.T) {
			parser := tsitter.NewParser()
			defer parser.Close()
			require.NoError(t, parser.SetLanguage(language))
			tree, err := parser.ParseCtx(t.Context(), nil, source)
			require.NoError(t, err)
			defer tree.Close()
			got := map[string]bool{}
			collectAwaitedCalls(tree.RootNode(), source, got)
			require.Equal(t, map[string]bool{"directSource": true, "wrappedSource": true, "pendingSource": false, "consume": true, "nestedSource": false, "innerSource": false, "innerSource().load": true}, got)
		})
	}
}

// TestCallResultAwaitedPython distinguishes a directly awaited call from a nested call.
func TestCallResultAwaitedPython(t *testing.T) {
	const source = `async def run():
    direct = await fetch()
    pending = fetch()
    nested = await consume(fetch())
`
	parser := tsitter.NewParser()
	defer parser.Close()
	require.NoError(t, parser.SetLanguage(python.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte(source))
	require.NoError(t, err)
	defer tree.Close()
	got := map[string]bool{}
	collectAwaitedCallsByLine(tree.RootNode(), []byte(source), got)
	require.Equal(t, map[string]bool{"fetch@2": true, "fetch@3": false, "fetch@4": false, "consume@4": true}, got)
}

func collectAwaitedCallsByLine(node *tsitter.Node, source []byte, result map[string]bool) {
	if node.Type() == "call" {
		function := node.ChildByFieldName("function")
		result[fmt.Sprintf("%s@%d", function.Content(source), int(node.StartPoint().Row)+1)] = CallResultAwaited(node)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		collectAwaitedCallsByLine(node.NamedChild(index), source, result)
	}
}

// collectAwaitedCalls records the helper decision for actual call nodes in the shared fixture.
func collectAwaitedCalls(node *tsitter.Node, source []byte, result map[string]bool) {
	if node.Type() == "call_expression" || node.Type() == "call" {
		function := node.ChildByFieldName("function")
		result[function.Content(source)] = CallResultAwaited(node)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		collectAwaitedCalls(node.NamedChild(index), source, result)
	}
}
