package java

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaConditionalDefinitionDiagnostics traces the original native fixture losses before query propagation.
func TestJavaConditionalDefinitionDiagnostics(t *testing.T) {
	source, err := os.ReadFile(javaFixturePath(t, "others/full-value-flow/java/ConditionalFlow.java"))
	require.NoError(t, err)
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("ConditionalFlow.java", source, nil)
	require.NoError(t, err)
	var definitionLosses []basetypes.StageDiagnostic
	for _, diagnostic := range result.Quality.Diagnostics {
		if diagnostic.Code != basetypes.GapValueDefinitionMissing {
			continue
		}
		encoded, err := json.Marshal(diagnostic)
		require.NoError(t, err)
		t.Logf("VALUE_DEFINITION_DIAGNOSTIC=%s", encoded)
		definitionLosses = append(definitionLosses, diagnostic)
	}
	require.Empty(t, definitionLosses, "literal instance field initializers must establish reaching definitions")
}
