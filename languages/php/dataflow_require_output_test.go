package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPRequireBeforeTopLevelOutput(t *testing.T) {
	const source = `<?php
require_once __DIR__ . '/external.php';
$input = source_value();
$other = source_value();
$copy = ($input);
$before = ob_get_contents();
ob_start();
echo $copy;
$output = ob_get_clean();`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("consumer.php", []byte(source), nil)
	require.NoError(t, err)
	ids := map[string]string{}
	for _, node := range result.Nodes {
		switch node.Name {
		case "input", "output", "before", "other":
			ids[node.Name] = node.ID
		}
	}
	for _, name := range []string{"input", "output", "before", "other"} {
		require.NotEmpty(t, ids[name], name)
	}
	require.True(t, phpTestValueReachable(result.Edges, ids["input"], ids["output"], false))
	require.False(t, phpTestValueReachable(result.Edges, ids["input"], ids["output"], true), "dynamic bindings must not prove the path")
	require.False(t, phpTestValueReachable(result.Edges, ids["input"], ids["before"], false), "a later output cannot reach an earlier read")
	require.False(t, phpTestValueReachable(result.Edges, ids["other"], ids["output"], false), "unrelated variables remain isolated")
	var found bool
	for _, diagnostic := range result.Quality.Diagnostics {
		found = found || diagnostic.Code == basetypes.GapOpaqueValueFlow && diagnostic.FilePath == "consumer.php" && diagnostic.Line == 5
	}
	require.True(t, found, "the dynamic assignment must report a located gap")
}

// TestPHPDynamicReturnRetainsCandidate preserves parenthesized values after an include.
func TestPHPDynamicReturnRetainsCandidate(t *testing.T) {
	const source = `<?php
function run() {
    require_once __DIR__ . '/external.php';
    $input = source_value();
    return ($input);
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("return.php", []byte(source), nil)
	require.NoError(t, err)
	var input, owner string
	for _, node := range result.Nodes {
		if node.Name == "input" {
			input = node.ID
		}
		if node.Name == "run" && node.Kind == basetypes.KindFunction {
			owner = node.ID
		}
	}
	require.NotEmpty(t, input)
	require.NotEmpty(t, owner)
	require.True(t, phpTestValueReachable(result.Edges, input, owner, false))
	require.False(t, phpTestValueReachable(result.Edges, input, owner, true))
}

// phpTestValueReachable checks graph reachability with an optional candidate-edge filter.
func phpTestValueReachable(edges []*basetypes.Edge, source, target string, verifiedOnly bool) bool {
	visited := map[string]bool{source: true}
	for changed := true; changed; {
		changed = false
		for _, edge := range edges {
			if edge.Kind == basetypes.EdgeValueFlow && (!verifiedOnly || !basetypes.IsCandidateValueEdge(edge)) && visited[edge.From] && !visited[edge.To] {
				visited[edge.To] = true
				changed = true
			}
		}
	}
	return visited[target]
}
