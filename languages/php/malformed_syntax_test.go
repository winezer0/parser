package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPMalformedSyntaxDoesNotInventRelations checks partial edits remain safe and conservative.
func TestPHPMalformedSyntaxDoesNotInventRelations(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"incomplete_function", "<?php\nfunction incomplete(Service $value,\n"},
		{"incomplete_inheritance", "<?php\nclass Child extends {\n"},
		{"incomplete_route", "<?php\nRoute::get('/items',\n"},
		{"incomplete_attribute", "<?php\n#[Route(path:\nclass Controller {}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewPHPExtractor().Extract("malformed.php", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindEvent {
					t.Errorf("fabricated route event: %#v", node)
				}
			}
		})
	}
}
