package returns

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
	cGrammar "github.com/winezer0/parser/tsitter/c"
	kotlinGrammar "github.com/winezer0/parser/tsitter/kotlin"
)

// TestExplicitReturnUsage verifies real return syntax and rejects unrelated call contexts.
func TestExplicitReturnUsage(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		language     *sitter.Language
		spec         *returnUsageSpec
		want         string
	}{
		{"c return", "char* f() { return selected(); }", cGrammar.GetLanguage(), ExplicitReturnUsageSpec, basetypes.ReturnUsageReturned},
		{"c parentheses", "char* f() { return (selected()); }", cGrammar.GetLanguage(), ExplicitReturnUsageSpec, basetypes.ReturnUsageReturned},
		{"c discarded", "void f() { selected(); }", cGrammar.GetLanguage(), ExplicitReturnUsageSpec, ""},
		{"c assigned", "void f() { char* value = selected(); }", cGrammar.GetLanguage(), ExplicitReturnUsageSpec, ""},
		{"kotlin return", "fun f(): String { return selected() }", kotlinGrammar.GetLanguage(), KotlinReturnUsageSpec, basetypes.ReturnUsageReturned},
		{"kotlin parentheses", "fun f(): String { return (selected()) }", kotlinGrammar.GetLanguage(), KotlinReturnUsageSpec, basetypes.ReturnUsageReturned},
		{"kotlin throw", "fun f(): Nothing { throw selected() }", kotlinGrammar.GetLanguage(), KotlinReturnUsageSpec, ""},
		{"kotlin discarded", "fun f() { selected() }", kotlinGrammar.GetLanguage(), KotlinReturnUsageSpec, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parser := sitter.NewParser()
			defer parser.Close()
			require.NoError(t, parser.SetLanguage(tc.language))
			source := []byte(tc.source)
			tree, err := parser.ParseCtx(t.Context(), nil, source)
			require.NoError(t, err)
			defer tree.Close()
			require.False(t, tree.RootNode().HasError())
			call := findExplicitReturnCall(tree.RootNode(), source)
			require.NotNil(t, call)
			require.Equal(t, tc.want, ClassifyReturnUsage(call, source, tc.spec))
			original := map[string]any{basetypes.MetaCallSiteID: "site"}
			meta := MergeReturnUsageMeta(original, call, source, tc.spec)
			require.Equal(t, "site", meta[basetypes.MetaCallSiteID])
			if tc.want == "" {
				require.NotContains(t, meta, basetypes.MetaReturnUsage)
			} else {
				require.Equal(t, tc.want, meta[basetypes.MetaReturnUsage])
				require.Equal(t, tc.want, MergeReturnUsageMeta(nil, call, source, tc.spec)[basetypes.MetaReturnUsage])
			}
		})
	}
	require.Empty(t, ClassifyReturnUsage(nil, nil, ExplicitReturnUsageSpec))
}

// findExplicitReturnCall selects the sole call occurrence without relying on its ancestors.
func findExplicitReturnCall(node *sitter.Node, source []byte) *sitter.Node {
	if node.Type() == "call_expression" && node.Content(source) == "selected()" {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if call := findExplicitReturnCall(node.NamedChild(i), source); call != nil {
			return call
		}
	}
	return nil
}
