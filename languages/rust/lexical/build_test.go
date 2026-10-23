package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/rust"
)

// parse retains the real grammar tree for the test lifetime.
func parse(t *testing.T, source string) *tsitter.Node {
	t.Helper()
	p := tsitter.NewParser()
	t.Cleanup(p.Close)
	require.NoError(t, p.SetLanguage(grammar.GetLanguage()))
	tree, err := p.ParseCtx(t.Context(), nil, []byte(source))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	require.False(t, tree.RootNode().HasError(), source)
	return tree.RootNode()
}

// TestRustScopes checks exact declaration positions across sequential and item environments.
func TestRustScopes(t *testing.T) {
	for _, tc := range []struct{ name, source, query, namespace, marker, declaration, state, kind string }{
		{"item forward", "fn run(){ target(); } fn target(){}", "target", "", "target();", "target(){}", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"before let", "fn run(){ use_it(x); let x = 1; }", "x", "", "use_it", "", basetypes.LexicalAbsent, ""},
		{"initializer old", "fn run(x: A){ let x = get(x); use_it(x); }", "x", "", "get(x)", "x: A", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"after let", "fn run(x: A){ let x = get(x); use_it(x); }", "x", "", "use_it(x)", "x =", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"second let", "fn run(){ let x = 1; let x = 2; use_it(x); }", "x", "", "use_it(x)", "x = 2", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"sibling", "fn run(){ {let x = 1;} {use_it(x);} }", "x", "", "use_it(x)", "", basetypes.LexicalAbsent, ""},
		{"nested item local", "fn run(x: A){ fn nested(){ use_it(x); } }", "x", "", "use_it(x)", "", basetypes.LexicalAbsent, ""},
		{"nested item peer", "fn run(){ fn nested(){ peer(); } fn peer(){} }", "peer", "", "peer();", "peer(){}", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"nested module", "fn target(){} mod m { fn run(){ target(); } }", "target", "", "target();", "", basetypes.LexicalAbsent, ""},
		{"closure capture", "fn run(x: A){ let c = move || use_it(x); }", "x", "", "use_it(x)", "x: A", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"closure parameter", "fn run(){ let c = |x: A| use_it(x); }", "x", "", "use_it(x)", "x: A", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"if let body", "fn run(){ if let Some(x) = value { use_it(x); } }", "x", "", "use_it(x)", "x) =", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"if let else", "fn run(){ if let Some(x) = value {} else { use_it(x); } }", "x", "", "use_it(x)", "", basetypes.LexicalAbsent, ""},
		{"while let", "fn run(){ while let Some(x) = value { use_it(x); } }", "x", "", "use_it(x)", "x) =", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"for iterable", "fn run(x: A){ for x in iter(x) { use_it(x); } }", "x", "", "iter(x)", "x: A", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"for body", "fn run(x: A){ for x in iter(x) { use_it(x); } }", "x", "", "use_it(x)", "x in", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"match guard", "fn run(){ match v { Some(x) if check(x) => use_it(x), None => other() } }", "x", "", "check(x)", "x) if", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"match sibling", "fn run(){ match v { Some(x) => use_it(x), _ => other(x) } }", "x", "", "other(x)", "", basetypes.LexicalAbsent, ""},
		{"constant pattern", "const KEY: i32 = 1; fn run(){ match v { KEY => use_it(KEY), x => other(x) } }", "KEY", "", "use_it(KEY)", "KEY: i32", basetypes.LexicalBound, basetypes.LexicalConstant},
		{"type separate", "struct X { value:i32 } fn run(){ let X = 1; use_it(X); }", "X", basetypes.LexicalNamespaceType, "use_it(X)", "X {", basetypes.LexicalBound, basetypes.LexicalType},
		{"rename", "use crate::model::Box as Alias; fn run(){ use_it(Alias); }", "Alias", basetypes.LexicalNamespaceType, "use_it(Alias)", "Alias;", basetypes.LexicalBound, basetypes.LexicalImport},
		{"generic", "fn run<T>(x:T){ use_it(x); }", "T", basetypes.LexicalNamespaceType, "use_it(x)", "T>", basetypes.LexicalBound, basetypes.LexicalType},
		{"glob", "use other::*; fn run(){ missing(); }", "missing", "", "missing();", "", basetypes.LexicalUnknown, ""},
		{"macro", "fn run(){ unknown!(); missing(); }", "missing", "", "missing();", "", basetypes.LexicalUnknown, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			got := index.LookupNamespace(tc.query, tc.namespace, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, tc.marker) + 1})
			require.Equal(t, tc.state, got.State, "%+v", got)
			require.Equal(t, tc.kind, got.Binding.Kind)
			if tc.declaration != "" {
				require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, tc.declaration) + 1}, got.Binding.Declaration)
			}
		})
	}
}
