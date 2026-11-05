package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

func TestFilterOutputModeCallResultsUsesExactCallSite(t *testing.T) {
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{
		{From: "owner", To: "curl_exec", Kind: basetypes.EdgeCalls, SourceFile: "flow.php", Line: 5, SourceCol: 3,
			Meta: map[string]any{basetypes.MetaCallContentMode: basetypes.CallContentModeOutput}},
		{From: "curl_exec", To: "output-result", Kind: basetypes.EdgeReturnsTo, SourceFile: "flow.php", Line: 5, SourceCol: 3,
			Meta: map[string]any{basetypes.MetaCallerCallable: "owner", basetypes.MetaReturnsToCall: true}},
		{From: "curl_exec", To: "return-result", Kind: basetypes.EdgeReturnsTo, SourceFile: "flow.php", Line: 8, SourceCol: 3,
			Meta: map[string]any{basetypes.MetaCallerCallable: "owner", basetypes.MetaReturnsToCall: true}},
		{From: "owner", To: "curl_exec", Kind: basetypes.EdgeCalls, SourceFile: "flow.php", Line: 8, SourceCol: 3,
			Meta: map[string]any{basetypes.MetaCallContentMode: basetypes.CallContentModeReturn}},
	}}

	filterOutputModeCallResults(result)

	var returnsToOutput, returnsToReturn bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		returnsToOutput = returnsToOutput || edge.To == "output-result"
		returnsToReturn = returnsToReturn || edge.To == "return-result"
	}
	require.False(t, returnsToOutput)
	require.True(t, returnsToReturn)
}
