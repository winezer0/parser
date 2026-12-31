package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestMaterializedClosureCallCoalesces checks exact call identity and rebuilding of extraction keys.
func TestMaterializedClosureCallCoalesces(t *testing.T) {
	for _, test := range []struct {
		name                     string
		present, meta, ambiguous bool
		column                   int
	}{
		{name: "new call", column: 4},
		{name: "structural call", present: true, meta: true, column: 4},
		{name: "empty metadata", present: true, column: 4},
		{name: "ambiguous position", present: true, ambiguous: true, column: 4},
		{name: "unknown position", present: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "main.go", Language: basetypes.LanguageGo, Result: result})
			callee := basetypes.ToNode{NodeKind: basetypes.KindClosure, Name: "literal", FilePath: "main.go", StartLine: 2, StartCol: 9, Language: basetypes.LanguageGo, IsResolved: true}
			fact := basetypes.CallFact{Caller: "caller", Callee: callee.ToNodeID(), CalleeNode: callee, CallLine: 3, CallCol: test.column}
			unresolved := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "action", Language: basetypes.LanguageGo}
			if test.present {
				edge := &basetypes.Edge{Kind: basetypes.EdgeCalls, From: fact.Caller, Line: fact.CallLine, SourceCol: fact.CallCol, ResolutionEvidence: basetypes.EvidenceSystemCatalog}
				edge.SetTarget(unresolved)
				if test.meta {
					edge.Meta = map[string]any{basetypes.MetaCandidateCount: 1}
				}
				result.AddEdge(edge)
			}
			if test.ambiguous {
				other := unresolved
				other.Name = "other"
				edge := &basetypes.Edge{Kind: basetypes.EdgeCalls, From: fact.Caller, Line: fact.CallLine, SourceCol: fact.CallCol}
				edge.SetTarget(other)
				result.AddEdge(edge)
			}
			materializeGoBaseFacts(&basetypes.FlowFactBuilder{Calls: []basetypes.CallFact{fact}}, em)
			want := 1
			if test.ambiguous {
				want = 3
			} else if test.present && test.column == 0 {
				want = 2
			}
			require.Len(t, result.Edges, want)
			var actual *basetypes.Edge
			for _, edge := range result.Edges {
				if edge.To == fact.Callee {
					actual = edge
				}
			}
			require.NotNil(t, actual)
			require.Equal(t, basetypes.ResolutionResolved, actual.ResolutionState)
			require.Zero(t, actual.ResolutionEvidence&basetypes.EvidenceSystemCatalog)
			require.Equal(t, fact.Callee, actual.Meta[basetypes.MetaCalleeTarget])
			result.AddEdge(actual)
			require.Len(t, result.Edges, want, "refined keys must be rebuilt")
		})
	}
}
