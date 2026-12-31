package jsts

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestPublishFlowBinding shares native declarations without replacing formal slots.
func TestPublishFlowBinding(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "sample.ts", Language: basetypes.LanguageTypeScript, Result: result})
	owner := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: "run", StartLine: 1})
	owner.ID = owner.IdentityTarget().NativeNodeID()
	result.AddNode(owner)
	binding := PrepareFlowBinding(em, basetypes.KindParam, "value", 1, 14)
	binding.ID = binding.IdentityTarget().NativeNodeID()
	require.Equal(t, binding.ID, PublishFlowBinding(em, owner.ID, binding, 2))
	repeated := PrepareFlowBinding(em, basetypes.KindParam, "value", 1, 14)
	repeated.ID = repeated.IdentityTarget().NativeNodeID()
	require.Equal(t, binding.ID, PublishFlowBinding(em, owner.ID, repeated, 3))
	require.Same(t, binding, result.NodeByID(binding.ID))
	require.Equal(t, 2, binding.Meta[basetypes.MetaPosition])
	require.Len(t, result.Edges, 1)
	require.Equal(t, owner.ID, result.Edges[0].To)
	require.Equal(t, binding.ID, result.Edges[0].From)
	require.Equal(t, basetypes.EdgeParamOf, result.Edges[0].Kind)

	conflict := PrepareFlowBinding(em, basetypes.KindParam, "other", 1, 14)
	conflict.ID = binding.ID
	require.Empty(t, PublishFlowBinding(em, owner.ID, conflict, 3))
	require.ErrorIs(t, basetypes.ValidateCanonicalNodeIDs(result), basetypes.ErrNodeIdentityCollision)
}
