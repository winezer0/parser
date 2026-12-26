package callsyntax

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/cpp"
	"github.com/winezer0/parser/tsitter/csharp"
	"github.com/winezer0/parser/tsitter/javascript"
	"github.com/winezer0/parser/tsitter/python"
	"github.com/winezer0/parser/tsitter/rust"
)

// TestCallableExecution checks native syntax without reading names, bodies or library conventions.
func TestCallableExecution(t *testing.T) {
	require.Empty(t, CallableExecution(nil, basetypes.LanguageGo, nil))
	require.Nil(t, RustCallableBody(nil))
	for _, test := range []struct {
		name, source, language string
		grammar                *tsitter.Language
		want                   []string
	}{
		{"javascript", "function outer() { return async () => 1; }", basetypes.LanguageJavaScript, javascript.GetLanguage(), []string{basetypes.CallableAsyncEager}},
		{"typescript", "async function f() {}", basetypes.LanguageTypeScript, javascript.GetLanguage(), []string{basetypes.CallableAsyncEager}},
		{"python", "async def f():\n    pass\n", basetypes.LanguagePython, python.GetLanguage(), []string{basetypes.CallableAsyncDeferred}},
		{"rust", "async fn f() {}", basetypes.LanguageRust, rust.GetLanguage(), []string{basetypes.CallableAsyncDeferred}},
		{"rust-block", "fn f() { let pending = async { selected(); }; }", basetypes.LanguageRust, rust.GetLanguage(), []string{basetypes.CallableAsyncDeferred}},
		{"csharp", "class C { public async Task F() {} }", basetypes.LanguageCSharp, csharp.GetLanguage(), []string{basetypes.CallableAsyncEager}},
		{"csharp-lambda", "class C { void Run() { Register(async () => { Selected(); }); } }", basetypes.LanguageCSharp, csharp.GetLanguage(), []string{basetypes.CallableAsyncEager}},
		{"ordinary", "function f() {}", basetypes.LanguageJavaScript, javascript.GetLanguage(), nil},
		{"async-generator", "async function* f() { yield 1; }", basetypes.LanguageJavaScript, javascript.GetLanguage(), []string{basetypes.CallableAsyncDeferred}},
		{"cpp-coroutine", "Task f() { co_await selected(); }", basetypes.LanguageCpp, cpp.GetLanguage(), []string{basetypes.CallableAsyncUnproven}},
		{"cpp-yield", "Task f() { co_yield selected(); }", basetypes.LanguageCpp, cpp.GetLanguage(), []string{basetypes.CallableAsyncUnproven}},
		{"cpp-ordinary", "Task f() { selected(); }", basetypes.LanguageCpp, cpp.GetLanguage(), nil},
		{"cpp-nested", "Task f() { auto nested=[]() -> Task { co_return; }; }", basetypes.LanguageCpp, cpp.GetLanguage(), []string{basetypes.CallableAsyncUnproven}},
		{"unsupported", "async function f() {}", basetypes.LanguageJava, javascript.GetLanguage(), nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			tree, err := prequery.ParseFile([]byte(test.source), test.grammar)
			require.NoError(t, err)
			defer tree.Close()
			var got []string
			require.NoError(t, tree.WithRootNode(func(root *tsitter.Node) error {
				require.Nil(t, RustCallableBody(root))
				var visit func(*tsitter.Node)
				visit = func(n *tsitter.Node) {
					if test.language == basetypes.LanguageRust && (n.Type() == "function_item" || n.Type() == RustAsyncBlock) {
						require.Equal(t, "block", RustCallableBody(n).Type())
					}
					if mode := CallableExecution(n, test.language, []byte(test.source)); mode != "" {
						got = append(got, mode)
					}
					for i := 0; i < int(n.NamedChildCount()); i++ {
						visit(n.NamedChild(i))
					}
				}
				visit(root)
				return nil
			}))
			require.Equal(t, test.want, got)
		})
	}
}

// TestAwaitTraversalBound fails closed on excessive wrappers and absent parents.
func TestAwaitTraversalBound(t *testing.T) {
	require.False(t, CallResultAwaited(nil))
	const wrappers = 40
	source := []byte("async function f() { await " + strings.Repeat("(", wrappers) + "selected()" + strings.Repeat(")", wrappers) + "; }")
	tree, err := prequery.ParseFile(source, javascript.GetLanguage())
	require.NoError(t, err)
	defer tree.Close()
	require.NoError(t, tree.WithRootNode(func(root *tsitter.Node) error {
		require.False(t, CallResultAwaited(root))
		var visit func(*tsitter.Node)
		visit = func(n *tsitter.Node) {
			if n.Type() == "call_expression" {
				require.False(t, CallResultAwaited(n))
			}
			for i := 0; i < int(n.NamedChildCount()); i++ {
				visit(n.NamedChild(i))
			}
		}
		visit(root)
		return nil
	}))
}
