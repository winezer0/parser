package pipeline

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestConservativeReadRetainsActualAlternatives prevents a conditional object read from losing one actual source.
func TestConservativeReadRetainsActualAlternatives(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	for _, id := range []string{"first", "second"} {
		result.AddNode(&basetypes.Node{ID: id, Kind: basetypes.KindLocal})
	}
	read := &basetypes.Node{Name: "read", Kind: basetypes.KindLocal, FilePath: "a.go", StartLine: 4, StartCol: 3,
		Meta: map[string]any{basetypes.MetaValueAccess: basetypes.ValueAccessRead, basetypes.MetaMemoryLocation: "first",
			basetypes.MetaValuePossibleObjects: []any{"first", "second", "second", "missing"}}}
	read.InitNodeID()
	result.AddNode(read)
	em := &tsemitter.NodeEmitter{Result: result}
	emitConservativeRead(em, basetypes.StageDiagnostic{NodeID: read.ID})
	if len(result.Edges) != 2 {
		t.Fatalf("got %d edges, want two actual distinct alternatives", len(result.Edges))
	}
	for _, edge := range result.Edges {
		if edge.To != read.ID || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate {
			t.Fatalf("invalid alternative: %+v", edge)
		}
	}
}
