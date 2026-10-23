package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/kotlin"
)

// TestParameterDefaultGrammarShape guards the sibling-expression representation of defaults.
func TestParameterDefaultGrammarShape(t *testing.T) {
	p := tsitter.NewParser()
	defer p.Close()
	require.NoError(t, p.SetLanguage(grammar.GetLanguage()))
	source := []byte("fun caller(value: Int = run(), run: () -> Unit) {}")
	tree, err := p.ParseCtx(t.Context(), nil, source)
	require.NoError(t, err)
	defer tree.Close()
	root := tree.RootNode()
	require.False(t, root.HasError())
	parameters := child(root.NamedChild(0), "function_value_parameters")
	require.NotNil(t, parameters)
	var actual []string
	for i := 0; i < int(parameters.NamedChildCount()); i++ {
		actual = append(actual, parameters.NamedChild(i).Type())
	}
	require.Equal(t, []string{"parameter", "call_expression", "parameter"}, actual)
}
