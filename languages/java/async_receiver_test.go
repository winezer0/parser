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
	require.Equal(t, "$call_result@69:105", receiver.Name)
	require.Equal(t, 3, receiver.StartLine)
}

// TestJavaParameterReceiverIdentity reuses exact emitted parameters across packages, repeated names and lambda shapes.
func TestJavaParameterReceiverIdentity(t *testing.T) {
	const source = `package app;
class Flow {
  Object first(java.io.File value) { return value.getAbsoluteFile().toPath(); }
  Object second(java.io.File value) { return value.toString(); }
  Object variadic(java.io.File... values) { return values.toString(); }
  Object typed() { java.util.function.Function<java.io.File,Object> f = (java.io.File value) -> { return value.toPath(); }; return f; }
  Object inferred() { java.util.function.Function<java.io.File,Object> f = value -> { return value.toString(); }; return f; }
}`
	for _, tc := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"base", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(tc.options).Extract("Flow.java", []byte(source), nil)
			require.NoError(t, err)
			nodes := map[string]*basetypes.Node{}
			for _, node := range result.Nodes {
				nodes[node.ID] = node
			}
			observed := map[int]bool{}
			for _, edge := range result.Edges {
				for _, id := range basetypes.CallReceiverValues(edge.Meta) {
					if basetypes.ToNodeFromID(id).NodeKind != basetypes.KindParam {
						continue
					}
					node := nodes[id]
					require.NotNil(t, node, "receiver must be an emitted parameter: %s", id)
					require.Equal(t, "app", node.PkgName)
					observed[node.StartLine] = true
				}
			}
			require.Equal(t, map[int]bool{3: true, 4: true, 5: true, 6: true, 7: true}, observed)
		})
	}
}

// TestJavaReceiverIdentityExcludesOpaqueContent retains content flow without treating it as another receiver.
func TestJavaReceiverIdentityExcludesOpaqueContent(t *testing.T) {
	const source = `class Flow { String run(String input) { Holder pending = Holder.create(input); pending.configure(input); String output = pending.join(); return output; } }`
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("receiver.java", []byte(source), nil)
	require.NoError(t, err)
	var receiver string
	reads := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "pending" {
			receiver = node.ID
		}
		if node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead && node.Meta[basetypes.MetaFieldPath] == basetypes.ContentStorageField {
			reads[node.ID] = true
		}
	}
	require.NotEmpty(t, receiver)
	require.NotEmpty(t, reads)
	observed, contentFlow := false, false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "join" {
			require.Equal(t, []string{receiver}, basetypes.CallReceiverValues(edge.Meta))
			content := basetypes.CallReceiverContentValues(edge.Meta)
			require.Contains(t, content, receiver)
			require.Greater(t, len(content), 1, "join must retain its frozen opaque content independently")
			for _, id := range content {
				require.True(t, id == receiver || reads[id], "content must belong to the actual receiver read")
			}
			observed = true
		}
		if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(edge.From).Name == "join" {
			require.Equal(t, []string{receiver}, basetypes.CallReceiverValues(edge.Meta))
			require.Greater(t, len(basetypes.CallReceiverContentValues(edge.Meta)), 1)
		}
		if edge.Kind == basetypes.EdgeValueFlow && reads[edge.From] {
			contentFlow = true
		}
	}
	require.True(t, observed)
	require.True(t, contentFlow)
}
