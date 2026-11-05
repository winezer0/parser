package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPCompositeExpressionSources checks parameter provenance through expressions.
func TestPHPCompositeExpressionSources(t *testing.T) {
	const source = `<?php
function run($input, $other) {
    $sum = $input + $other;
    $list = [$input, $other];
    $first = $list[0];
    $maybe = $input ?? $other;
    $picked = $input ? $other : $input;
}
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPHPExtractorWithOptions(options).Extract("composite.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam || node.Kind == basetypes.KindLocal {
			ids[node.Name] = node.ID
		}
		if node.StartLine == 5 && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
			ids["first_read"] = node.ID
			wantKey := (basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "0"}).Identity()
			if node.Meta[basetypes.MetaContainerKey] != wantKey {
				t.Fatalf("first element key = %#v, want %s", node.Meta, wantKey)
			}
		}
	}
	if ids["first_read"] == "" {
		t.Fatal("missing actual first-element read value")
	}
	want := map[int]map[string]string{
		3: {"input": "sum", "other": "sum"},
		4: {"input": "list", "other": "list"},
		5: {"first_read": "first"},
		6: {"input": "maybe", "other": "maybe"},
		7: {"input": "picked", "other": "picked"},
	}
	seen := map[int]map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		for from, to := range want[edge.Line] {
			if edge.From == ids[from] && edge.To == ids[to] {
				if seen[edge.Line] == nil {
					seen[edge.Line] = map[string]bool{}
				}
				seen[edge.Line][from] = true
			}
		}
	}
	for line, values := range want {
		for from, to := range values {
			if !seen[line][from] {
				t.Errorf("missing %s -> %s value_flow on line %d", from, to, line)
			}
		}
	}
}
