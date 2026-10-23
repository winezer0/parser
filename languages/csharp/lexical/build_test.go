package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/csharp"
)

// parse keeps the real grammar and tree alive until test cleanup.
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

// TestDeclarationQueries checks independently specified occupancy and initialization.
func TestDeclarationQueries(t *testing.T) {
	for _, tc := range []struct{ name, source, query, marker, state, kind string }{
		{"parameter", "class C { void F(string x) { Use(x); } }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"out parameter", "class C { void F(out int x) { Use(x); } }", "x", "Use", basetypes.LexicalUninitialized, basetypes.LexicalParameter},
		{"parameter isolation", "class C { void F(string x) {} void G() { Use(x); } }", "x", "Use", basetypes.LexicalAbsent, ""},
		{"before local", "class C { int x; void F() { Use(x); int x = 1; } }", "x", "Use", basetypes.LexicalUninitialized, basetypes.LexicalVariable},
		{"self initializer", "class C { int x; void F() { int x = Use(x); } }", "x", "Use", basetypes.LexicalUninitialized, basetypes.LexicalVariable},
		{"after initializer", "class C { void F() { int x = 1; Use(x); } }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"multiple declarators", "class C { void F() { int x = 1, y = Use(x); } }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"sibling block", "class C { void F() { { int x = 1; } { Use(x); } } }", "x", "Use", basetypes.LexicalAbsent, ""},
		{"field before declaration", "class C { void F() { Use(x); } int x; }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalField},
		{"inherited unknown", "class C : B { void F() { Use(x); } }", "x", "Use", basetypes.LexicalUnknown, ""},
		{"partial member unknown", "partial class C { void F() { Use(x); } }", "x", "Use", basetypes.LexicalUnknown, ""},
		{"own member before inheritance", "class C : B { int x; void F() { Use(x); } }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalField},
		{"foreach body", "class C { void F() { foreach (int x in values) { Use(x); } } }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"foreach source", "class C { void F() { foreach (int x in values) { Use(x); } } }", "x", "values", basetypes.LexicalAbsent, ""},
		{"catch parameter", "class C { void F() { try {} catch (Exception x) { Use(x); } } }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"lambda parameter", "class C { void F() { System.Action<int> f = x => Use(x); } }", "x", "Use", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"forward local function", "class C { void F() { Use(G); void G() {} } }", "G", "Use", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"alias before namespace uncertainty", "using A = B; using Other; class C { void F() { Use(A); } }", "A", "Use", basetypes.LexicalBound, basetypes.LexicalImport},
		{"namespace import uncertainty", "using Other; class C { void F() { Use(A); } }", "A", "Use", basetypes.LexicalUnknown, ""},
		{"namespace alias isolation", "namespace N { using A = B; class C {} } namespace N { class D { void F() { Use(A); } } }", "A", "Use", basetypes.LexicalAbsent, ""},
		{"file namespace alias", "namespace N; using A = B; class C { void F() { Use(A); } }", "A", "Use", basetypes.LexicalBound, basetypes.LexicalImport},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			at := basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, tc.marker) + 1}
			got := index.Lookup(tc.query, at)
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.kind, got.Binding.Kind)
			encoded, err := shared.Encode(snapshot)
			require.NoError(t, err)
			decoded, err := shared.Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: encoded}})
			require.NoError(t, err)
			require.Equal(t, got, decoded.Lookup(tc.query, at))
		})
	}
}

// TestFileNamespaceAliasShadow selects the inner alias's exact declaration token.
func TestFileNamespaceAliasShadow(t *testing.T) {
	source := "using A = Outer; namespace N; using A = Inner; class C { void F() { Use(A); } }"
	snapshot := Build(parse(t, source), []byte(source))
	require.True(t, snapshot.Complete, snapshot.Diagnostics)
	index, err := shared.New(snapshot)
	require.NoError(t, err)
	got := index.Lookup("A", basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "Use") + 1})
	require.Equal(t, basetypes.LexicalBound, got.State)
	require.Equal(t, "Inner", got.Binding.TypeName)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.LastIndex(source, "A =") + 1}, got.Binding.Declaration)
}

// TestInitializerTypes keeps only syntax-proven local construction types.
func TestInitializerTypes(t *testing.T) {
	for _, tc := range []struct{ declaration, want string }{
		{"Box x = Get();", "Box"}, {"var x = new Box();", "Box"}, {"var x = Get();", ""},
	} {
		t.Run(tc.declaration, func(t *testing.T) {
			source := "class C { void F() { " + tc.declaration + " Use(x); } }"
			index, err := shared.New(Build(parse(t, source), []byte(source)))
			require.NoError(t, err)
			got := index.Lookup("x", basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "Use") + 1})
			require.Equal(t, basetypes.LexicalBound, got.State)
			require.Equal(t, tc.want, got.Binding.TypeName)
		})
	}
}

// TestTypeCategoryAndOverloads preserves type lookup and every overload declaration.
func TestTypeCategoryAndOverloads(t *testing.T) {
	source := "class A {} class C<T> { void F<U>() { int A = 1; Use(A); } void F(int x) {} }"
	snapshot := Build(parse(t, source), []byte(source))
	index, err := shared.New(snapshot)
	require.NoError(t, err)
	at := basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "Use") + 1}
	require.Equal(t, basetypes.LexicalVariable, index.Lookup("A", at).Binding.Kind)
	for _, name := range []string{"A", "T", "U"} {
		got := index.LookupNamespace(name, basetypes.LexicalNamespaceType, at)
		require.Equal(t, basetypes.LexicalBound, got.State, name)
		require.Equal(t, basetypes.LexicalType, got.Binding.Kind, name)
	}
	got := index.Lookup("F", at)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "F<U>") + 1}, got.Binding.Declaration)
	require.Equal(t, []basetypes.LexicalPosition{{Line: 1, Column: strings.Index(source, "F(int") + 1}}, got.Binding.AdditionalDeclarations)
}

// TestMethodTypeParameterHeader keeps generic names visible in return types.
func TestMethodTypeParameterHeader(t *testing.T) {
	source := "class C { U F<U>(U x) { return x; } }"
	index, err := shared.New(Build(parse(t, source), []byte(source)))
	require.NoError(t, err)
	at := basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "U F") + 1}
	got := index.LookupNamespace("U", basetypes.LexicalNamespaceType, at)
	require.Equal(t, basetypes.LexicalBound, got.State)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "U>") + 1}, got.Binding.Declaration)
	require.Equal(t, basetypes.LexicalAbsent, index.Lookup("x", at).State)
}

// TestIncompleteSyntax prevents unsupported constructs from proving absence.
func TestIncompleteSyntax(t *testing.T) {
	for _, source := range []string{"global using A = B; class C {}", "class C { void F() { var q = from x in xs select x; } }", "class C { C(int x) : base(x) {} }", "class C { void F(int x = 1) {} }"} {
		snapshot := Build(parse(t, source), []byte(source))
		require.False(t, snapshot.Complete)
		index, err := shared.New(snapshot)
		require.NoError(t, err)
		require.Equal(t, basetypes.LexicalUnknown, index.Lookup("missing", basetypes.LexicalPosition{Line: 1, Column: 1}).State)
	}
	require.False(t, Build(nil, nil).Complete)
	empty := Build(parse(t, ""), nil)
	require.True(t, empty.Complete)
	_, err := shared.New(empty)
	require.NoError(t, err)
}
