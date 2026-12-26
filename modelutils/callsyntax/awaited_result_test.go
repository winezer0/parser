package callsyntax

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/cpp"
	"github.com/winezer0/parser/tsitter/typescript"
)

// TestNativeCppAwait inspects actual coroutine syntax and excludes nested argument evaluation.
func TestNativeCppAwait(t *testing.T) {
	const source = "Task run() { co_await selected(); co_await wrapper(selected()); selected(); }"
	tree, err := prequery.ParseFile([]byte(source), cpp.GetLanguage())
	require.NoError(t, err)
	defer tree.Close()
	require.NoError(t, tree.WithRootNode(func(root *tsitter.Node) error {
		var got []bool
		var visit func(*tsitter.Node)
		visit = func(node *tsitter.Node) {
			if node.Type() == "call_expression" {
				got = append(got, CallResultAwaited(node))
			}
			for i := 0; i < int(node.NamedChildCount()); i++ {
				visit(node.NamedChild(i))
			}
		}
		visit(root)
		require.Equal(t, []bool{true, true, false, false}, got)
		return nil
	}))
}

// TestAwaitTypeOnlyWrappers keeps erased type syntax separate from actual nested computations.
func TestAwaitTypeOnlyWrappers(t *testing.T) {
	const source = "async function run() { await (first() as Promise<number>); await (second() satisfies Promise<number>); await (<Promise<number>>third()); await wrap(nested()); }"
	tree, err := prequery.ParseFile([]byte(source), typescript.GetLanguage())
	require.NoError(t, err)
	defer tree.Close()
	var got []bool
	require.NoError(t, tree.WithRootNode(func(root *tsitter.Node) error {
		var visit func(*tsitter.Node)
		visit = func(n *tsitter.Node) {
			if n.Type() == "call_expression" {
				got = append(got, CallResultAwaited(n))
			}
			for i := 0; i < int(n.NamedChildCount()); i++ {
				visit(n.NamedChild(i))
			}
		}
		visit(root)
		return nil
	}))
	require.Equal(t, []bool{true, true, true, true, false}, got)
}
