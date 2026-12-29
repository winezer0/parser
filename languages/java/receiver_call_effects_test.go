package java

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaDiscardedReceiverCallPreservesContent verifies actual mutations, aliases, ordering and unrelated objects.
func TestJavaDiscardedReceiverCallPreservesContent(t *testing.T) {
	const source = `class Example {
  String run(StringBuilder builder, StringBuilder other, String input) {
    StringBuilder alias = builder;
    String before = builder.toString();
    builder.append(input);
    String unrelated = other.toString();
    return alias.toString();
  }
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewJavaExtractorWithOptions(options).Extract("receiver.java", []byte(source), nil)
			require.NoError(t, err)
			var write *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaOutputReceiver] == true && node.Meta[basetypes.MetaCallLine] == 5 {
					write = node
				}
			}
			require.NotNil(t, write)
			require.Equal(t, basetypes.ValueAssumptionOpaqueOutput, write.Meta[basetypes.MetaValueAssumption])
			require.NotEmpty(t, write.Meta[basetypes.MetaCallSiteID])
			require.NotEmpty(t, write.Meta[basetypes.MetaOccurrenceID])
			var input, later bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				input = input || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "input"
				if edge.From == write.ID {
					require.Greater(t, edge.Line, 5, "a call must never consume its own post-call receiver write")
					later = later || edge.Line == 7
				}
			}
			require.True(t, input)
			require.True(t, later, "receiver aliases retain the possible content write")
		})
	}
}
