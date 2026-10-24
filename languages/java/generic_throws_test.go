package java

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestGenericThrowsRetainsSelectedTypeParameter accepts legal type-variable exception declarations.
func TestGenericThrowsRetainsSelectedTypeParameter(t *testing.T) {
	for _, source := range []string{
		"interface Converter<T, E extends Throwable> { T apply(String value) throws E; }",
		"class Demo { <E extends Exception> void run(E value) throws E { throw value; } }",
	} {
		t.Run(source, func(t *testing.T) {
			result, err := NewJavaExtractor().Extract("Demo.java", []byte(source), nil)
			require.NoError(t, err)
			var parameter *basetypes.Node
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindGenericParam && node.Name == "E" {
					parameter = node
				}
			}
			require.NotNil(t, parameter)
			var targets []string
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeThrows {
					targets = append(targets, edge.To)
				}
			}
			require.Equal(t, []string{parameter.ID}, targets)
		})
	}
}
