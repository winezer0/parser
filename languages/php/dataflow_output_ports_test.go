package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPLocalOutputPort(t *testing.T) {
	const source = `<?php
function producer() {
    $inner = source();
    echo $inner;
    return 'constant';
}
function consumer() {
    $before = ob_get_clean();
    producer();
    $after = ob_get_clean();
    return $after;
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("ports.php", []byte(source), nil)
			require.NoError(t, err)
			var port, inner, producer string
			for _, node := range result.Nodes {
				switch node.Name {
				case phpPossibleOutputName:
					owner, _ := node.Meta[basetypes.MetaCallerCallable].(string)
					if basetypes.ToNodeFromID(owner).Name == "producer" {
						port = node.ID
					}
				case "inner":
					inner = node.ID
				case "producer":
					if node.Kind == basetypes.KindFunction {
						producer = node.ID
					}
				}
			}
			require.NotEmpty(t, port)
			require.NotEmpty(t, inner)
			require.NotEmpty(t, producer)
			var sourceEdge, callEdge, returnedOutput bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				sourceEdge = sourceEdge || edge.From == inner && edge.To == port && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
				callEdge = callEdge || edge.From == port && edge.Line == 9 && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
				returnedOutput = returnedOutput || edge.From == inner && edge.To == producer
			}
			require.True(t, sourceEdge)
			require.True(t, callEdge)
			require.False(t, returnedOutput)
		})
	}
}

func TestPHPOutputPortRecursiveCallsAreBounded(t *testing.T) {
	const source = `<?php
function first() { second(); }
function second() { first(); echo source(); }
function capture($dynamic) {
    $dynamic();
    missing();
    first();
    return ob_get_clean();
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("recursive.php", []byte(source), nil)
	require.NoError(t, err)
	ports := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Name == phpPossibleOutputName {
			ports[node.ID] = true
		}
	}
	require.Len(t, ports, 3, "unresolved dynamic calls retain same-file callable candidates")
	var links int
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && ports[edge.From] && ports[edge.To] {
			require.NotEqual(t, edge.From, edge.To)
			require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
			links++
		}
	}
	require.Equal(t, 5, links, "recursive and dynamic candidate calls retain their distinct call sites")
	require.False(t, result.Quality.Truncated)
}
