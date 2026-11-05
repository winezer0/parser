package typescript

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestNestedCallReceiverKeepsActualResult checks the chained call's value identity.
func TestNestedCallReceiverKeepsActualResult(t *testing.T) {
	src := []byte(`function run(input: string) { return make(input).then(value => value.data); }`)
	result, err := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("nested.ts", src, nil)
	require.NoError(t, err)
	var receiver string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).SymbolName() == "then" {
			values := basetypes.CallReceiverValues(edge.Meta)
			require.Len(t, values, 1)
			receiver = values[0]
		}
	}
	require.NotEmpty(t, receiver)
	var actual bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == receiver && basetypes.ToNodeFromID(edge.From).SymbolName() == "make" {
			actual = true
		}
	}
	require.True(t, actual, "inner call result must be the outer receiver")
}
