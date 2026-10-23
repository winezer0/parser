package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestTypeAndConstructorEvaluationEnvironments checks generic occupancy and header expression scopes.
func TestTypeAndConstructorEvaluationEnvironments(t *testing.T) {
	for _, tc := range []struct {
		name, source, kind string
	}{
		{"alias", "class Box\ntypealias run = Box\nfun caller() { run() }", basetypes.LexicalType},
		{"function generic", "fun <run> caller() { run() }", basetypes.LexicalType},
		{"class generic", "class Box<run> {\nfun caller() { run() }\n}", basetypes.LexicalType},
		{"local class self name", "fun caller() {\nclass run {\nfun member() { run() }\n}\n}", basetypes.LexicalType},
		{"constructor default lambda", "class Box(val callback: (() -> Unit) -> Unit = { run: () -> Unit -> run() })", basetypes.LexicalParameter},
		{"delegated constructor lambda", "class Box : Parent({ run: () -> Unit -> run() })", basetypes.LexicalParameter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := shared.New(buildTestFacts(t, tc.source, "caller.kt"))
			require.NoError(t, err)
			got := index.Lookup("run", callPosition(tc.source))
			require.Equal(t, basetypes.LexicalBound, got.State)
			require.Equal(t, tc.kind, got.Binding.Kind)
			require.Equal(t, "run", got.Binding.Name)
			require.Positive(t, got.Binding.Declaration.Line)
			require.False(t, got.Dynamic)
		})
	}
}
