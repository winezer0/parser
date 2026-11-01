package tsemitter

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestEmitRouterFactPreservesOccurrence checks owner defaults and distinct same-line registrations.
func TestEmitRouterFactPreservesOccurrence(t *testing.T) {
	for _, scope := range []string{"", "configure"} {
		t.Run("scope="+scope, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			em := NewNodeEmitter(NodeEmitterConfig{FilePath: "routes.py", FileID: "file", Language: basetypes.LanguagePython, Result: result})
			fact := basetypes.RouterFact{Framework: basetypes.FrameworkFlask, ScopeID: scope, Operation: basetypes.RouterOperationUse, Line: 7}
			em.EmitRouterFact(fact)
			fact.Participants = []basetypes.RouteParticipant{{Expression: "auth", Line: 7, Column: 8}}
			em.EmitRouterFact(fact)
			fact.Participants = []basetypes.RouteParticipant{{Expression: "audit", Line: 7, Column: 19}}
			em.EmitRouterFact(fact)
			require.Len(t, result.Nodes, 3)
			require.Len(t, result.Edges, 3)
			if scope == "" {
				scope = "file"
			}
			for index, node := range result.Nodes {
				require.Equal(t, scope, node.Meta[basetypes.MetaRouterScopeID])
				require.Equal(t, "routes.py", node.FilePath)
				require.Equal(t, 7, node.StartLine)
				require.Equal(t, basetypes.EdgeEmits, result.Edges[index].Kind)
				require.Equal(t, node.ID, result.Edges[index].To)
			}
			require.NotEqual(t, result.Nodes[1].ID, result.Nodes[2].ID)
			participants, valid := basetypes.DecodeRouteParticipants(result.Nodes[1].Meta[basetypes.MetaRouteParticipants])
			require.True(t, valid)
			require.Equal(t, []basetypes.RouteParticipant{{Expression: "auth", Line: 7, Column: 8, SourceFile: "routes.py"}}, participants)
		})
	}
}
