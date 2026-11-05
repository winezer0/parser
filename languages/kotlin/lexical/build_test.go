package lexical

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/kotlin"
)

// TestIndexedReceiverFixturesRequireCompleteGrammar prevents missing semicolons from erasing facts.
func TestIndexedReceiverFixturesRequireCompleteGrammar(t *testing.T) {
	for _, path := range []string{"builtin-binding/kotlin-member/Caller.kt", "receiver-flow/kotlin/Flow.kt", "full-value-flow/kotlin/conditional.kt", "full-value-flow/kotlin/async.kt"} {
		t.Run(path, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("../../../../vulndemo/others", path))
			require.NoError(t, err)
			facts := buildTestFacts(t, string(source), path)
			require.NotEmpty(t, facts.Bindings)
		})
	}
}

// buildTestFacts parses real Kotlin syntax and checks the adapter's shared contract.
func buildTestFacts(t *testing.T, source, path string, imports ...basetypes.ImportBindingFact) *basetypes.LexicalSnapshot {
	t.Helper()
	p := tsitter.NewParser()
	defer p.Close()
	require.NoError(t, p.SetLanguage(grammar.GetLanguage()))
	tree, err := p.ParseCtx(t.Context(), nil, []byte(source))
	require.NoError(t, err)
	defer tree.Close()
	require.False(t, tree.RootNode().HasError(), "%s\n%s", source, tree.RootNode().String())
	facts := Build(tree.RootNode(), []byte(source), path, imports)
	require.True(t, facts.Complete)
	require.Empty(t, facts.Diagnostics)
	_, err = shared.New(facts)
	require.NoError(t, err)
	return facts
}

// callPosition finds the final test call independently of the extracted declarations.
func callPosition(source string) basetypes.LexicalPosition {
	prefix := source[:strings.LastIndex(source, "run()")]
	return basetypes.LexicalPosition{Line: strings.Count(prefix, "\n") + 1, Column: len(prefix) - strings.LastIndex(prefix, "\n")}
}

// TestDeclarationEnvironments distinguishes statement order from file-level forward lookup.
func TestDeclarationEnvironments(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		path   string
		state  string
		kind   string
	}{
		{"future file function", "fun caller() { run() }\nfun run(value: Int = 1) {}", "caller.kt", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"future script function", "fun caller() { run() }\nfun run(value: Int = 1) {}", "caller.kts", basetypes.LexicalAbsent, ""},
		{"parameter", "fun caller(run: () -> Unit) { run() }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"local variable", "fun caller() { val run = action; run() }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"future local", "fun caller() { run(); val run = action }", "caller.kt", basetypes.LexicalAbsent, ""},
		{"recursive local function", "fun caller() { fun run() { run() } }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"member", "class Box {\nfun run(value: Int = 1) {}\nfun caller() { run() }\n}", "caller.kt", basetypes.LexicalBound, basetypes.LexicalFunction},
		{"lambda parameter", "fun caller() { consume { run -> run() } }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"captured earlier local", "fun caller() { val run = action; val callback = { run() } }", "caller.kt", basetypes.LexicalUnknown, basetypes.LexicalVariable},
		{"captured future local", "fun caller() { val callback = { run() }; val run = action }", "caller.kt", basetypes.LexicalAbsent, ""},
		{"loop binding", "fun caller() { for (run in values) { run() } }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"loop destructuring", "fun caller() { for ((run, _) in values) { run() } }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"iterable before loop binding", "fun caller() { for (run in run()) {} }", "caller.kt", basetypes.LexicalAbsent, ""},
		{"after loop", "fun caller() { for (run in values) {}\nrun() }", "caller.kt", basetypes.LexicalAbsent, ""},
		{"catch parameter", "fun caller() { try {} catch (run: Failure) { run() } }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"when subject", "fun caller() { when (val run = action) { else -> run() } }", "caller.kt", basetypes.LexicalBound, basetypes.LexicalVariable},
		{"default future parameter", "fun caller(value: Unit = run(), run: () -> Unit) {}", "caller.kt", basetypes.LexicalUninitialized, basetypes.LexicalParameter},
		{"default earlier parameter", "fun caller(run: () -> Unit, value: Unit = run()) {}", "caller.kt", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"default own parameter", "fun caller(run: () -> Unit = run()) {}", "caller.kt", basetypes.LexicalUninitialized, basetypes.LexicalParameter},
		{"default excludes body local", "fun caller(value: Unit = run()) { val run = action }", "caller.kt", basetypes.LexicalAbsent, ""},
		{"constructor initialization parameter", "class Box(run: () -> Unit) { val value = run()\n}", "caller.kt", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"constructor parameter excluded from method", "class Box(run: () -> Unit) { fun caller() { run() }\n}", "caller.kt", basetypes.LexicalAbsent, ""},
		{"constructor property in method", "class Box(val run: () -> Unit) { fun caller() { run() }\n}", "caller.kt", basetypes.LexicalUnknown, basetypes.LexicalField},
		{"setter parameter", "class Box {\nvar x: Int = 0\nset(run) { run() }\n}\n", "caller.kt", basetypes.LexicalBound, basetypes.LexicalParameter},
		{"secondary constructor parameter", "class Box {\nconstructor(run: () -> Unit) { run() }\n}\n", "caller.kt", basetypes.LexicalBound, basetypes.LexicalParameter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := buildTestFacts(t, tc.source, tc.path)
			index, err := shared.New(facts)
			require.NoError(t, err)
			got := index.Lookup("run", callPosition(tc.source))
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.kind, got.Binding.Kind)
			if tc.kind != "" {
				require.Equal(t, "run", got.Binding.Name)
				require.Positive(t, got.Binding.Declaration.Line)
				require.Positive(t, got.Binding.Declaration.Column)
			}
		})
	}
}

// TestOverloadIdentitiesRemainDistinct preserves source overloads behind one occupied name.
func TestOverloadIdentitiesRemainDistinct(t *testing.T) {
	source := "fun run(value: Int) {}\nfun run(value: String) {}\nfun caller() { run() }"
	facts := buildTestFacts(t, source, "caller.kt")
	index, err := shared.New(facts)
	require.NoError(t, err)
	got := index.Lookup("run", callPosition(source))
	require.Equal(t, basetypes.LexicalBound, got.State)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: 5}, got.Binding.Declaration)
	require.Equal(t, []basetypes.LexicalPosition{{Line: 2, Column: 5}}, got.Binding.AdditionalDeclarations)
}
