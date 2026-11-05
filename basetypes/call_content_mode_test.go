package basetypes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCallContentModeMergesAsDerivedEdgeMetadata(t *testing.T) {
	existing := &Edge{From: "owner", To: ToNode{NodeKind: KindFunction, Name: "curl_exec"}.ToNodeID(),
		Kind: EdgeCalls, SourceFile: "flow.php", Line: 5, SourceCol: 3, ResolutionState: ResolutionResolved,
		Meta: map[string]any{MetaCallSiteID: "site"}}
	result := &ExtractionResult{}
	result.AddEdge(existing)
	enriched := CloneEdgeWithMeta(existing, map[string]any{MetaCallContentMode: CallContentModeReturn})
	require.NotSame(t, existing, enriched)
	result.AddEdge(enriched)
	require.Len(t, result.Edges, 1)
	require.Equal(t, CallContentModeReturn, result.Edges[0].Meta[MetaCallContentMode])

	result.AddEdge(CloneEdgeWithMeta(existing, map[string]any{MetaCallContentMode: CallContentModeOutput}))
	require.Equal(t, CallContentModeUnknown, result.Edges[0].Meta[MetaCallContentMode], "conflicting modes must remain conservative")
}
