package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPReferenceVariadicAndPromotedParameters checks parameter identity and ordinal slots.
func TestPHPReferenceVariadicAndPromotedParameters(t *testing.T) {
	const source = `<?php
class Service {}
class Holder {
    function __construct(private Service $service) {}
    function run(Service &$input, Service ...$rest): Service { return $input; }
}
`
	result, err := NewPHPExtractor().Extract("parameter_forms.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"service": 1, "input": 1, "rest": 2}
	seen := map[string]bool{}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindParam {
			continue
		}
		if pos, ok := want[node.Name]; ok {
			if node.Meta[basetypes.MetaPosition] != pos {
				t.Errorf("%s position=%#v, want %d", node.Name, node.Meta[basetypes.MetaPosition], pos)
			}
			seen[node.Name] = true
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("missing parameter %s", name)
		}
	}
}
