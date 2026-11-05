package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestUnknownMethodResultObligation retains unknown sources and isolates actual result slots and stage ownership.
func TestUnknownMethodResultObligation(t *testing.T) {
	checkUnknownCallResultObligation(t, basetypes.KindMethod)
}

// TestUnknownFunctionResultObligation preserves the original binding alongside an explicit candidate obligation.
func TestUnknownFunctionResultObligation(t *testing.T) {
	checkUnknownCallResultObligation(t, basetypes.KindFunction)
}

// checkUnknownCallResultObligation keeps source evidence and admission-gated obligations distinct.
func checkUnknownCallResultObligation(t *testing.T, kind basetypes.NodeKind) {
	for _, admitted := range []bool{false, true} {
		result := &basetypes.ExtractionResult{}
		em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Result: result, FilePath: "result.go", Language: basetypes.LanguageGo})
		owner := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: "owner", FilePath: "result.go", StartLine: 1})
		value := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindLocal, Name: "value", FilePath: "result.go", StartLine: 2})
		result.AddNode(owner)
		result.AddNode(value)
		target := basetypes.ToNode{NodeKind: kind, Name: "Unknown", Language: basetypes.LanguageGo}
		original := em.Edge(tsemitter.EdgeSpec{From: target.ToNodeID(), To: basetypes.ToNodeFromID(value.ID), Kind: basetypes.EdgeReturnsTo, Line: 2, SourceCol: 3,
			Meta: map[string]any{basetypes.MetaCallerCallable: owner.ID, basetypes.MetaReturnsToCall: true, basetypes.MetaReturnPosition: 1}})
		result.AddEdge(original)
		emitConservativeCallResults(em, map[string]bool{owner.ID: admitted})
		require.Equal(t, original, result.Edges[0])
		if !admitted {
			require.Len(t, result.Edges, 1)
			continue
		}
		require.Len(t, result.Edges, 2)
		obligation := result.Edges[1]
		require.Equal(t, owner.ID, obligation.From)
		require.Equal(t, value.ID, obligation.To)
		require.Equal(t, 1, obligation.Meta[basetypes.MetaReturnPosition])
		require.Equal(t, basetypes.ValueProofCandidate, obligation.Meta[basetypes.MetaValueProof])
		require.Equal(t, basetypes.ValueAssumptionOpaqueCall, obligation.Meta[basetypes.MetaValueAssumption])
	}
}
