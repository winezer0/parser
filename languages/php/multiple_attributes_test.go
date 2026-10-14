package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPMultipleAttributesKeepSeparateTargets checks one attribute group with two named arguments.
func TestPHPMultipleAttributesKeepSeparateTargets(t *testing.T) {
	const source = `<?php
class Listener {
    #[AsEventListener(event: EventA::class), AsMessageHandler(handles: MessageB::class)]
    function handle() {}
}
`
	result, err := NewPHPExtractor().Extract("attributes.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeConsumes {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		seen[target.Name] = true
		if edge.Line != 3 {
			t.Errorf("attribute line=%d", edge.Line)
		}
	}
	if len(seen) != 2 || !seen["EventA"] || !seen["MessageB"] {
		t.Errorf("targets=%#v", seen)
	}
}
