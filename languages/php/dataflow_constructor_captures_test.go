package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPConstructorCandidatesRetainArgumentsAndLexicalCaptures checks opaque object configuration and isolation.
func TestPHPConstructorCandidatesRetainArgumentsAndLexicalCaptures(t *testing.T) {
	const source = `<?php
function run($direct, $captured, $other) {
    $before = $other;
    $client = new Client($direct, ['handler' => function () use ($captured) { return $captured; }]);
    $independent = new Client($other);
    return $client;
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("constructor.php", []byte(source), nil)
			require.NoError(t, err)
			seen := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || basetypes.ToNodeFromID(edge.To).Name != "client" || edge.Meta[basetypes.MetaValueAssumption] != basetypes.ValueAssumptionOpaqueCall {
					continue
				}
				require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
				require.Equal(t, 4, edge.Line)
				require.Positive(t, edge.SourceCol)
				seen[basetypes.ToNodeFromID(edge.From).Name]++
			}
			require.Equal(t, 1, seen["direct"])
			require.Equal(t, 1, seen["captured"])
			require.Zero(t, seen["other"])
			found := false
			for _, gap := range result.Quality.Diagnostics {
				found = found || gap.Code == basetypes.GapOpaqueValueFlow && gap.Line == 4 && gap.Column > 0
			}
			require.True(t, found, "constructor uncertainty must retain its location")
		})
	}
}

// TestPHPConstructorReferenceCaptureRetainsLaterWrite distinguishes lexical reference from value capture.
func TestPHPConstructorReferenceCaptureRetainsLaterWrite(t *testing.T) {
	const source = `<?php
function run($old, $new) {
    $byval = $old;
    $byref = $old;
    $first = new Client(['handler' => function () use ($byval) { return $byval; }]);
    $second = new Client(['handler' => function () use (&$byref) { return $byref; }]);
    $byval = $new;
    $byref = $new;
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("constructor.php", []byte(source), nil)
			require.NoError(t, err)
			var reference, value bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate {
					continue
				}
				from, to := basetypes.ToNodeFromID(edge.From), basetypes.ToNodeFromID(edge.To)
				reference = reference || from.Name == "byref" && from.StartLine == 8 && to.Name == "second"
				value = value || from.Name == "byval" && from.StartLine == 7 && to.Name == "first"
			}
			require.True(t, reference, "later reference write must remain a candidate")
			require.False(t, value, "later by-value write must not be treated as a capture")
		})
	}
}

// TestPHPConstructorAliasKeepsCaptureSnapshot checks local aliases and value capture timing.
func TestPHPConstructorAliasKeepsCaptureSnapshot(t *testing.T) {
	const source = `<?php
function run($old, $new) {
    $body = $old;
    $handler = function () use ($body) { return $body; };
    $body = $new;
    $alias = $handler;
    $client = new Client(['handler' => $alias]);
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("constructor.php", []byte(source), nil)
			require.NoError(t, err)
			var initial, later bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate || basetypes.ToNodeFromID(edge.To).Name != "client" {
					continue
				}
				from := basetypes.ToNodeFromID(edge.From)
				initial = initial || from.Name == "body" && from.StartLine == 3
				later = later || from.Name == "body" && from.StartLine == 5
			}
			require.True(t, initial)
			require.False(t, later, "value captures must use the closure-creation snapshot")
		})
	}
}

// TestPHPConstructorAliasBudgetReportsIncomplete verifies bounded alias traversal exposes its original operation.
func TestPHPConstructorAliasBudgetReportsIncomplete(t *testing.T) {
	const source = `<?php
function run($input) {
    $handler = function () use ($input) { return $input; };
    $alias = $handler;
    $client = new Client(['handler' => $alias]);
}`
	options := pipeline.FullValueFlowOptions()
	options.MaxAsyncBindings = 1
	result, err := NewPHPExtractorWithOptions(options).Extract("constructor.php", []byte(source), nil)
	require.NoError(t, err)
	require.True(t, result.Quality.Truncated)
	found := false
	for _, gap := range result.Quality.Diagnostics {
		found = found || gap.Code == basetypes.GapValueBindingBudget && gap.Line == 5 && gap.Column > 0 && gap.NodeID != ""
	}
	require.True(t, found, "alias budget exhaustion must retain the constructor location")
}

// TestPHPStoredOptionsPreserveCaptureSnapshot keeps a closure stored in an earlier array assignment.
func TestPHPStoredOptionsPreserveCaptureSnapshot(t *testing.T) {
	const source = `<?php
function run($old, $new) {
    $body = $old;
    $options = ['handler' => function () use ($body) { return $body; }];
    $body = $new;
    $client = new Client($options);
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("constructor.php", []byte(source), nil)
			require.NoError(t, err)
			var initial, later bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate || basetypes.ToNodeFromID(edge.To).Name != "client" {
					continue
				}
				from := basetypes.ToNodeFromID(edge.From)
				initial = initial || from.Name == "body" && from.StartLine == 3
				later = later || from.Name == "body" && from.StartLine == 5
			}
			require.True(t, initial)
			require.False(t, later)
		})
	}
}

// TestPHPIncrementalOptionsPreserveCaptureSnapshot follows a handler written into an existing options array.
func TestPHPIncrementalOptionsPreserveCaptureSnapshot(t *testing.T) {
	const source = `<?php
function run($old, $new) {
    $body = $old;
    $options = [];
    $options['handler'] = function () use ($body) { return $body; };
    $body = $new;
    $copy = $options;
    $other = [];
    $other['handler'] = function () use ($new) { return $new; };
    $client = new Client($copy);
    $otherClient = new Client($other);
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("constructor.php", []byte(source), nil)
			require.NoError(t, err)
			var initial, later, crossed bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate {
					continue
				}
				from := basetypes.ToNodeFromID(edge.From)
				target := basetypes.ToNodeFromID(edge.To).Name
				initial = initial || target == "client" && from.Name == "body" && from.StartLine == 3
				later = later || target == "client" && from.Name == "body" && from.StartLine == 6
				crossed = crossed || target == "otherClient" && from.Name == "body" && from.StartLine == 3
			}
			require.True(t, initial)
			require.False(t, later)
			require.False(t, crossed)
		})
	}
}
