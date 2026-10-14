package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPNestedArrowCapturesExcludeParameters checks lexical capture ownership.
func TestPHPNestedArrowCapturesExcludeParameters(t *testing.T) {
	const source = `<?php
function outer($seed) {
    $base = $seed;
    $fn = fn($x) =>
        fn($y) => $base + $x + $y;
}
`
	result, err := NewPHPExtractor().Extract("nested_arrows.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	captures := map[int]map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCaptures {
			continue
		}
		if captures[edge.Line] == nil {
			captures[edge.Line] = map[string]bool{}
		}
		if name, ok := edge.Meta[basetypes.MetaCapturedVar].(string); ok {
			captures[edge.Line][name] = true
		}
	}
	if !captures[4]["base"] || captures[4]["x"] || captures[4]["y"] {
		t.Errorf("outer arrow captures=%#v", captures[4])
	}
	if !captures[5]["base"] || !captures[5]["x"] || captures[5]["y"] {
		t.Errorf("inner arrow captures=%#v", captures[5])
	}
}
