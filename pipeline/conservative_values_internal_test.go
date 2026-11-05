package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestConservativeValueBoundaries rejects missing, unselected and non-read endpoints.
func TestConservativeValueBoundaries(t *testing.T) {
	emitConservativeValues(nil, nil)
	emitConservativeValues(&tsemitter.NodeEmitter{}, nil)
	emitConservativeValues(&tsemitter.NodeEmitter{Result: &basetypes.ExtractionResult{}}, nil)
	result := &basetypes.ExtractionResult{}
	owner := &basetypes.Node{ID: "owner", Kind: basetypes.KindFunction}
	rejected := &basetypes.Node{ID: "rejected", Kind: basetypes.KindFunction}
	result.AddNode(owner)
	result.AddNode(rejected)
	result.AddNode(&basetypes.Node{ID: "local", Kind: basetypes.KindLocal})
	em := &tsemitter.NodeEmitter{Result: result}
	emitConservativeValues(em, &basetypes.HandlerCtx{FullValueFlowCandidates: map[string]bool{"owner": true}})
	require.Equal(t, true, owner.Meta[basetypes.MetaConservativeValueFlow])
	require.Nil(t, rejected.Meta[basetypes.MetaConservativeValueFlow])
	for _, name := range []string{"missing read", "write", "no object", "self", "missing object"} {
		t.Run(name, func(t *testing.T) {
			read := &basetypes.Node{ID: name, Meta: map[string]any{basetypes.MetaValueAccess: basetypes.ValueAccessRead}}
			switch name {
			case "write":
				read.Meta[basetypes.MetaValueAccess] = basetypes.ValueAccessWrite
			case "self":
				read.Meta[basetypes.MetaMemoryLocation] = read.ID
			case "missing object":
				read.Meta[basetypes.MetaMemoryLocation] = "absent"
			}
			if name != "missing read" {
				result.AddNode(read)
			}
			emitConservativeRead(em, basetypes.StageDiagnostic{NodeID: read.ID})
			require.Empty(t, result.Edges)
		})
	}
}
