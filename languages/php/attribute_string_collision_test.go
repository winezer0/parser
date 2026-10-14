package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPAttributeStringTextDoesNotCreateTarget checks unrelated named values.
func TestPHPAttributeStringTextDoesNotCreateTarget(t *testing.T) {
	const source = `<?php
class Listener {
    #[AsEventListener(label: 'event: Fake')]
    function onEvent() {}
    #[AsMessageHandler(label: 'handles: Fake')]
    function onMessage() {}
}
`
	result, err := NewPHPExtractor().Extract("attribute_collision.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeConsumes {
			continue
		}
		if edge.Line == 3 || edge.Line == 5 {
			t.Errorf("attribute string text fabricated target: %#v", edge)
		}
	}
}
