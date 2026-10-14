package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPFullFlowExpressionSources checks bounded unary, conditional, and array flow.
func TestPHPFullFlowExpressionSources(t *testing.T) {
	const source = `<?php
function run($input, $flag) {
    $negative = -$input;
    $chosen = $flag ? $input : 1;
    $items = [$input];
    $wrapped = ($input);
    $fallback = $input ?: 1;
}
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPHPExtractorWithOptions(options).Extract("expressions.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
		}
	}
	if inputID == "" {
		t.Fatal("missing input parameter")
	}
	want := map[int]string{3: "negative", 4: "chosen", 5: "items", 6: "wrapped", 7: "fallback"}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow || edge.From != inputID {
			continue
		}
		name, ok := want[edge.Line]
		if !ok {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == name && target.NodeKind == basetypes.KindLocal {
			seen[edge.Line] = true
		}
	}
	for line, name := range want {
		if !seen[line] {
			t.Errorf("missing input -> %s flow at line %d", name, line)
		}
	}
}
