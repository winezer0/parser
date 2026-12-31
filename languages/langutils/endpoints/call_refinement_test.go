package endpoints

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestRefineCallableCall validates exact occurrence proof and preserves unrelated structural facts.
func TestRefineCallableCall(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*basetypes.Edge, *basetypes.CallFact)
		want   bool
	}{
		{"exact", nil, true},
		{"unknown column", func(_ *basetypes.Edge, f *basetypes.CallFact) { f.CallCol = 0 }, false},
		{"other caller", func(e *basetypes.Edge, _ *basetypes.CallFact) { e.From = "other" }, false},
		{"other line", func(e *basetypes.Edge, _ *basetypes.CallFact) { e.Line++ }, false},
		{"other column", func(e *basetypes.Edge, _ *basetypes.CallFact) { e.SourceCol++ }, false},
		{"other kind", func(e *basetypes.Edge, _ *basetypes.CallFact) { e.Kind = basetypes.EdgeArgOf }, false},
		{"non closure", func(_ *basetypes.Edge, f *basetypes.CallFact) { f.CalleeNode.NodeKind = basetypes.KindFunction }, false},
		{"unknown target", func(_ *basetypes.Edge, f *basetypes.CallFact) { f.Callee = "" }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			to := basetypes.ToNode{NodeKind: basetypes.KindClosure, Name: "literal", FilePath: "app.go", Language: basetypes.LanguageGo, StartLine: 3, IsResolved: true}
			fact := basetypes.CallFact{Caller: "caller", CalleeNode: to, Callee: to.ToNodeID(), CallLine: 4, CallCol: 2}
			pending := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "selected", Language: basetypes.LanguageGo}
			unknown := pending.ToNodeID()
			edge := &basetypes.Edge{From: fact.Caller, To: unknown, Kind: basetypes.EdgeCalls, Line: 4, SourceCol: 2,
				ResolutionEvidence: basetypes.EvidenceSystemCatalog, ArgCount: basetypes.ArityPtr(basetypes.ExactArity(1)), Meta: map[string]any{basetypes.MetaCallSiteID: "site"}}
			edge.SetTarget(pending)
			if tc.change != nil {
				tc.change(edge, &fact)
			}
			require.Equal(t, tc.want, RefineCallableCall(edge, fact))
			if !tc.want {
				require.Equal(t, unknown, edge.To)
				return
			}
			require.Equal(t, fact.Callee, edge.To)
			require.Equal(t, basetypes.OriginASTResolved, edge.Origin)
			require.Equal(t, basetypes.ResolutionResolved, edge.ResolutionState)
			require.Zero(t, edge.ResolutionEvidence&basetypes.EvidenceSystemCatalog)
			require.Equal(t, basetypes.ArityPtr(basetypes.ExactArity(1)), edge.ArgCount)
			require.Equal(t, "site", edge.Meta[basetypes.MetaCallSiteID])
			require.Equal(t, fact.Callee, edge.Meta[basetypes.MetaCalleeTarget])
		})
	}
	require.False(t, RefineCallableCall(nil, basetypes.CallFact{}))
}
