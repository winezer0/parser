package java

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaCallbackParameterReceiver retains the actual functional receiver before resolution.
func TestJavaCallbackParameterReceiver(t *testing.T) {
	source, err := os.ReadFile(javaFixturePath(t, "others/full-value-flow/java/Flow.java"))
	require.NoError(t, err)
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("Flow.java", source, nil)
	require.NoError(t, err)
	var calls []*basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 14 {
			calls = append(calls, edge)
		}
	}
	require.Len(t, calls, 1)
	require.Equal(t, "callback", calls[0].Meta[basetypes.MetaLexicalName])
	require.Equal(t, basetypes.LexicalNamespaceValue, calls[0].Meta[basetypes.MetaLexicalNamespace])
}
