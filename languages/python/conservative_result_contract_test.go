package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// opaqueResultObligation validates an added conservative obligation without hiding original endpoint regressions.
func opaqueResultObligation(t *testing.T, edge *basetypes.Edge) bool {
	t.Helper()
	if edge.Kind != basetypes.EdgeReturnsTo || edge.From != edge.Meta[basetypes.MetaCallerCallable] || edge.Meta[basetypes.MetaValueAssumption] != basetypes.ValueAssumptionOpaqueCall {
		return false
	}
	if edge.Meta[basetypes.MetaCandidate] != true || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate || edge.Line <= 0 || edge.SourceCol <= 0 {
		t.Errorf("invalid opaque result obligation: %+v", edge)
	}
	return true
}
