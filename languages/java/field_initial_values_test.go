package java

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaFieldInitialValues keeps implicit literal/default definitions separate from unknown constructor effects.
func TestJavaFieldInitialValues(t *testing.T) {
	source, err := os.ReadFile(javaFixturePath(t, "others/full-value-flow/java/InitialValues.java"))
	require.NoError(t, err)
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("InitialValues.java", source, nil)
	require.NoError(t, err)
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod {
			owners[node.Name] = node.ID
		}
	}
	for _, test := range []struct {
		name    string
		missing bool
	}{{"literal", false}, {"defaultValue", false}, {"separate", false}, {"constructor", true}, {"dynamic", true}, {"block", true}, {"inherited", true}} {
		t.Run(test.name, func(t *testing.T) {
			require.NotEmpty(t, owners[test.name])
			var losses []basetypes.StageDiagnostic
			for _, diagnostic := range result.Quality.Diagnostics {
				if diagnostic.Code == basetypes.GapValueDefinitionMissing && diagnostic.Symbol == owners[test.name] {
					losses = append(losses, diagnostic)
				}
			}
			if test.missing {
				require.Len(t, losses, 1)
				require.NotEmpty(t, losses[0].NodeID)
				require.Positive(t, losses[0].Column)
			} else {
				require.Empty(t, losses)
			}
		})
	}
	objects := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Name == javaInitialValueName && node.Meta[basetypes.MetaCallerCallable] == owners["separate"] {
			objects[node.Meta[basetypes.MetaMemoryLocation].(string)] = true
		}
	}
	require.Len(t, objects, 2, "initial values cannot collapse distinct allocations")
}
