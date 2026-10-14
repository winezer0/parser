package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPLaravelBindingStringAndDynamicTargets checks container target evidence.
func TestPHPLaravelBindingStringAndDynamicTargets(t *testing.T) {
	const source = `<?php
class Provider {
    function register($dynamic) {
        $this->app->bind('Contract', 'Impl');
        $this->app->singleton('Other', $dynamic);
    }
}
`
	result, err := NewPHPExtractor().Extract("bindings.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]map[string]string{
		4: {"Contract": "bind", "Impl": "useClass"},
		5: {"Other": "singleton"},
	}
	seen := map[int]map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeProvides {
			continue
		}
		values, ok := want[edge.Line]
		if !ok {
			t.Errorf("unexpected binding line: %#v", edge)
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		binding, ok := values[target.Name]
		if !ok || edge.Meta[basetypes.MetaBinding] != binding {
			t.Errorf("unexpected binding: %#v target=%#v", edge, target)
			continue
		}
		if seen[edge.Line] == nil {
			seen[edge.Line] = map[string]bool{}
		}
		seen[edge.Line][target.Name] = true
	}
	for line, names := range want {
		for name := range names {
			if !seen[line][name] {
				t.Errorf("missing binding %s at line %d", name, line)
			}
		}
	}
}
