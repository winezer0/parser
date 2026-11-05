package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestGoLiteralArgumentEvidence distinguishes predeclared nil, literals and shadowed names.
func TestGoLiteralArgumentEvidence(t *testing.T) {
	for _, sample := range []struct {
		name, declaration, argument string
		want                        bool
	}{
		{"nil", "", "nil", false},
		{"wrapped", "", "(nil)", false},
		{"string", "", `"fixed"`, true},
		{"integer", "", "42", true},
		{"shadowed nil", "nil := input;", "nil", false},
		{"parameter", "", "input", false},
		{"expression", "", "input + input", false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			source := "package p\nfunc run(input string) { " + sample.declaration + " consume(" + sample.argument + ") }"
			result, err := NewGoExtractor().Extract("literal.go", []byte(source), nil)
			require.NoError(t, err)
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				found = true
				require.Equal(t, sample.want, basetypes.CallArgumentIsLiteral(edge.Meta, 1))
				require.False(t, basetypes.CallArgumentIsLiteral(edge.Meta, 2))
				if sample.name == "nil" || sample.name == "wrapped" {
					require.Equal(t, []string{"1"}, edge.Meta[basetypes.MetaCallNilArguments])
					require.NotContains(t, edge.Meta, basetypes.MetaCallNilBuiltinProven)
				}
			}
			require.True(t, found)
		})
	}
}
