package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/kotlin"
)

// TestIncompleteInputsNeverProveAbsence preserves recovery and missing-import diagnostics.
func TestIncompleteInputsNeverProveAbsence(t *testing.T) {
	for _, tc := range []struct {
		name, source, diagnostic string
		nilRoot, recovered       bool
	}{
		{"missing root", "", "incomplete Kotlin syntax", true, false},
		{"automatic semicolon recovery", "class A { fun run() {} }", "incomplete Kotlin syntax", false, true},
		{"missing import facts", "import other.run\nfun caller() { run() }", "missing Kotlin import binding", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var root *tsitter.Node
			if !tc.nilRoot {
				p := tsitter.NewParser()
				defer p.Close()
				require.NoError(t, p.SetLanguage(grammar.GetLanguage()))
				tree, err := p.ParseCtx(t.Context(), nil, []byte(tc.source))
				require.NoError(t, err)
				defer tree.Close()
				root = tree.RootNode()
				require.Equal(t, tc.recovered, root.HasError())
			}
			facts := Build(root, []byte(tc.source), "caller.kt", nil)
			require.False(t, facts.Complete)
			require.Equal(t, []string{tc.diagnostic}, facts.Diagnostics)
			index, err := shared.New(facts)
			require.NoError(t, err)
			require.Equal(t, basetypes.LexicalLookup{State: basetypes.LexicalUnknown}, index.Lookup("run", basetypes.LexicalPosition{Line: 1, Column: 1}))
		})
	}
}

// TestImplicitLambdaParameterDoesNotInventSourceIdentity distinguishes inferred and explicit parameter lists.
func TestImplicitLambdaParameterDoesNotInventSourceIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, source, state string
		implicit            bool
	}{
		{"unknown inferred arity", "fun caller() { val callback = { it } }", basetypes.LexicalUnknown, true},
		{"explicit zero parameters", "fun caller() { val callback = { -> it } }", basetypes.LexicalAbsent, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := buildTestFacts(t, tc.source, "caller.kt")
			index, err := shared.New(facts)
			require.NoError(t, err)
			got := index.Lookup("it", basetypes.LexicalPosition{Line: 1, Column: len(tc.source) - 4})
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.implicit, got.Binding.Implicit)
			require.Equal(t, basetypes.LexicalPosition{}, got.Binding.Declaration)
		})
	}
}
