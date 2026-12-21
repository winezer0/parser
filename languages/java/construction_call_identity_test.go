package java

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestJavaConstructorCallAndResultShareOccurrence(t *testing.T) {
	source := []byte(`import okhttp3.OkHttpClient; class Use { static Object run() { OkHttpClient client = new OkHttpClient(); return client; } }`)
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("Use.java", source, nil)
	require.NoError(t, err)
	defer result.Tree.Release()

	var call *basetypes.Edge
	var binding *basetypes.Edge
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaIsConstructor] == true && basetypes.ToNodeFromID(edge.To).Name == "OkHttpClient" {
			call = edge
		}
		if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(edge.From).Name == "OkHttpClient" && basetypes.ToNodeFromID(edge.To).Name == "client" {
			binding = edge
		}
	}
	require.NotNil(t, call)
	require.NotNil(t, binding)
	require.Equal(t, call.Meta[basetypes.MetaCallSiteID], binding.Meta[basetypes.MetaCallSiteID])
	require.Equal(t, call.Meta[basetypes.MetaOccurrenceID], binding.Meta[basetypes.MetaOccurrenceID])
}
