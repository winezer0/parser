package java

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaCallResultReceiverValues preserves the actual receiver independently of stage edge deduplication.
func TestJavaCallResultReceiverValues(t *testing.T) {
	const source = `class Flow { String read(String input) { Holder pending = Holder.completedFuture(input); String output = pending.join(); return output; } }`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaExtractorWithOptions(options).Extract("receiver.java", []byte(source), nil)
		require.NoError(t, err)
		var receiver string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindLocal && node.Name == "pending" {
				receiver = node.ID
			}
		}
		require.NotEmpty(t, receiver)
		var observed []string
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReturnsTo && len(basetypes.CallReceiverValues(edge.Meta)) > 0 {
				observed = append(observed, basetypes.CallReceiverValues(edge.Meta)...)
			}
		}
		require.Equal(t, []string{receiver}, observed)
	}
}

// TestJavaChainedCallReceiverValuesUsesOccurrenceIdentity distinguishes nested calls with one start column.
func TestJavaChainedCallReceiverValuesUsesOccurrenceIdentity(t *testing.T) {
	const source = `class Flow {
    Object run(String input) {
        Object request = Client.newBuilder(URI.create(input)).build();
        return request;
    }
}`
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("receiver.java", []byte(source), nil)
	require.NoError(t, err)
	var build *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "build" {
			build = edge
			break
		}
	}
	require.NotNil(t, build)
	values := basetypes.CallReceiverValues(build.Meta)
	require.Len(t, values, 1)
	receiver := basetypes.ToNodeFromID(values[0])
	require.Equal(t, basetypes.KindLocal, receiver.NodeKind)
	require.Equal(t, javaCallResultLocalName, receiver.Name)
	require.Equal(t, 3, receiver.StartLine)
}
