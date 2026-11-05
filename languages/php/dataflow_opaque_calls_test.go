package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPCallProducedObjectMutationRetainsTimedCandidates covers weak writes and unrelated values.
func TestPHPCallProducedObjectMutationRetainsTimedCandidates(t *testing.T) {
	const source = `<?php
function run($old, $new, $other) {
    $handle = make_handle($old);
    $before = inspect($handle);
    configure($handle, $new);
    $after = inspect($handle);
    $unrelated = $other;
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("opaque.php", []byte(source), nil)
			require.NoError(t, err)
			var write *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 5 {
					require.Nil(t, write)
					write = node
				}
			}
			require.NotNil(t, write)
			require.Equal(t, basetypes.ValueAssumptionOpaqueOutput, write.Meta[basetypes.MetaValueAssumption])
			var sourceCandidate, laterRead, earlierRead bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				sourceCandidate = sourceCandidate || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "new" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
				laterRead = laterRead || edge.From == write.ID && edge.Line == 6
				earlierRead = earlierRead || edge.From == write.ID && (edge.Line == 4 || edge.Line == 7)
			}
			require.True(t, sourceCandidate)
			require.True(t, laterRead)
			require.False(t, earlierRead)
		})
	}
}

// TestPHPUnknownParameterMayBeMutableObject retains candidate effects for object-valued arguments.
func TestPHPUnknownParameterMayBeMutableObject(t *testing.T) {
	const source = `<?php
function run($handle, $new) {
    configure($handle, $new);
    $after = inspect($handle);
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("parameter.php", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 3 {
			write = node
		}
	}
	require.NotNil(t, write)
	var sourceCandidate, laterRead bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		sourceCandidate = sourceCandidate || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "new" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
		laterRead = laterRead || edge.From == write.ID && edge.Line == 4
	}
	require.True(t, sourceCandidate)
	require.True(t, laterRead)
}

// TestPHPEmptyObjectLoopCarriesMutation checks the independent full-flow stage as well as the combined pipeline.
func TestPHPEmptyObjectLoopCarriesMutation(t *testing.T) {
	const source = `<?php
function run($new, $flag) {
    $handle = make_handle();
    $other = make_handle();
    $before = inspect($other);
    while ($flag) {
        $inside = inspect($handle);
        configure($handle, $new);
    }
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("loop.php", []byte(source), nil)
			require.NoError(t, err)
			var write *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 8 {
					write = node
				}
			}
			require.NotNil(t, write)
			require.Equal(t, 1, write.Meta[basetypes.MetaLoopDepth])
			var loopRead, earlyRead string
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID {
					if edge.Line == 7 && edge.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate {
						loopRead = edge.To
					}
					if edge.Line == 5 {
						earlyRead = edge.To
					}
				}
			}
			require.NotEmpty(t, loopRead)
			require.Empty(t, earlyRead)
			var argument bool
			for _, edge := range result.Edges {
				argument = argument || edge.Kind == basetypes.EdgeArgOf && edge.From == loopRead && edge.Line == 7 && edge.Meta[basetypes.MetaArgIndex] == 1
			}
			require.True(t, argument)
		})
	}
}

// TestPHPMethodReceiverMutationRetainsCandidateState keeps possible writes on the actual receiver.
func TestPHPMethodReceiverMutationRetainsCandidateState(t *testing.T) {
	const source = `<?php
function run($input) {
    $object = make_object();
    $before = $object->read();
    $object->configure($input);
    $after = $object->read();
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("receiver.php", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputReceiver] == true && node.Meta[basetypes.MetaCallLine] == 5 {
			write = node
		}
	}
	require.NotNil(t, write)
	var sourceCandidate, laterRead, earlierRead bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		sourceCandidate = sourceCandidate || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "input" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
		laterRead = laterRead || edge.From == write.ID && edge.Line == 6
		earlierRead = earlierRead || edge.From == write.ID && edge.Line == 4
	}
	require.True(t, sourceCandidate)
	require.True(t, laterRead)
	require.False(t, earlierRead)
}
