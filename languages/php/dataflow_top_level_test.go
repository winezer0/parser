package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPTopLevelOutputCapture(t *testing.T) {
	const source = `<?php
$topInput = source_value();
$topCopy = $topInput;
ob_start();
echo $topCopy;
$topOutput = ob_get_clean();`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("top.php", []byte(source), nil)
			require.NoError(t, err)
			var input, output string
			for _, node := range result.Nodes {
				if node.Name == "topInput" {
					input = node.ID
				}
				if node.Name == "topOutput" {
					output = node.ID
				}
			}
			require.NotEmpty(t, input)
			require.NotEmpty(t, output)
			visited := map[string]bool{input: true}
			for changed := true; changed; {
				changed = false
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeValueFlow && visited[edge.From] && !visited[edge.To] {
						visited[edge.To] = true
						changed = true
					}
				}
			}
			require.True(t, visited[output], "top-level output must remain reachable")
		})
	}
}

func TestPHPAnonymousClassArgumentIsExecuted(t *testing.T) {
	const source = `<?php
$argInput = source_value();
$object = new class(side_effect($argInput)) {};`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("anonymous.php", []byte(source), nil)
	require.NoError(t, err)
	var input string
	for _, node := range result.Nodes {
		if node.Name == "argInput" {
			input = node.ID
		}
	}
	require.NotEmpty(t, input)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == input && basetypes.ToNodeFromID(edge.To).Name == "side_effect" {
			return
		}
	}
	t.Fatal("anonymous class constructor argument call must be analyzed")
}

func TestPHPConstructorCanOutputArgument(t *testing.T) {
	const source = `<?php
$input = source_value();
ob_start();
new class($input) { public function __construct($value) { echo $value; } };
$output = ob_get_clean();`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("constructor.php", []byte(source), nil)
	require.NoError(t, err)
	var input, output string
	for _, node := range result.Nodes {
		switch node.Name {
		case "input":
			input = node.ID
		case "output":
			output = node.ID
		}
	}
	require.NotEmpty(t, input)
	require.NotEmpty(t, output)
	visited := map[string]bool{input: true}
	for changed := true; changed; {
		changed = false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && visited[edge.From] && !visited[edge.To] {
				visited[edge.To] = true
				changed = true
			}
		}
	}
	require.True(t, visited[output], "constructor arguments may be emitted into the active output buffer")
}

func TestPHPStaticMethodOutputCandidate(t *testing.T) {
	const source = `<?php
class Producer { public static function emit() { $internal = source_value(); echo $internal; } }
ob_start();
Producer::emit();
$output = ob_get_clean();`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("method.php", []byte(source), nil)
	require.NoError(t, err)
	var input, output string
	for _, node := range result.Nodes {
		switch node.Name {
		case "internal":
			input = node.ID
		case "output":
			output = node.ID
		}
	}
	require.NotEmpty(t, input)
	require.NotEmpty(t, output)
	visited := map[string]bool{input: true}
	for changed := true; changed; {
		changed = false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && visited[edge.From] && !visited[edge.To] {
				visited[edge.To] = true
				changed = true
			}
		}
	}
	require.True(t, visited[output], "local method output may reach the caller's buffer")
}

func TestPHPMethodOutputAmbiguityIsCandidate(t *testing.T) {
	const source = `<?php
class A { public static function emit() { $actual = source_value(); echo $actual; } }
class B { public static function emit() { $possible = source_value(); echo $possible; } }
ob_start(); A::emit(); $output = ob_get_clean();`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("methods.php", []byte(source), nil)
	require.NoError(t, err)
	ports, origins := map[string]bool{}, map[string]bool{}
	for _, node := range result.Nodes {
		if node.Name == phpPossibleOutputName {
			ports[node.ID] = true
		}
		if node.Name == "actual" || node.Name == "possible" {
			origins[node.ID] = true
		}
	}
	require.Len(t, ports, 2)
	require.Len(t, origins, 2)
	found := map[string]bool{}
	for _, edge := range result.Edges {
		if origins[edge.From] && ports[edge.To] && edge.Kind == basetypes.EdgeValueFlow {
			require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
			found[edge.From] = true
		}
	}
	require.Len(t, found, 2, "same-name local methods remain conservative candidates")
	require.Equal(t, basetypes.StageStatusPartial, result.Quality.OverallStatus)
}
