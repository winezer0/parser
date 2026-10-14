package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPArrowLocalAssignmentDoesNotBecomeCapture checks lexical capture boundaries.
func TestPHPArrowLocalAssignmentDoesNotBecomeCapture(t *testing.T) {
	const source = `<?php
function outer($seed) {
    $fn = fn() => ($local = $seed) + $local;
}
`
	result, err := NewPHPExtractor().Extract("arrow_local.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCaptures || edge.Line != 3 {
			continue
		}
		if name, ok := edge.Meta[basetypes.MetaCapturedVar].(string); ok {
			seen[name] = true
		}
	}
	if len(seen) != 1 || !seen["seed"] {
		t.Errorf("arrow captures=%#v", seen)
	}
}
