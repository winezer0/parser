package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPPropertyScopesInTraitAndAnonymousClass checks property evidence stays with its container.
func TestPHPPropertyScopesInTraitAndAnonymousClass(t *testing.T) {
	const source = `<?php
class Service { function execute() {} }
trait UsesService {
    private Service $service;
    function traitRun() { $this->service->execute(); }
}
$holder = new class {
    private Service $service;
    function run() { $this->service->execute(); }
};
`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("property_containers.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls || (edge.Line != 5 && edge.Line != 9) {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "execute" && target.Name != "execute" {
					continue
				}
				if target.TypeName != "Service" {
					t.Errorf("line %d receiver=%#v", edge.Line, target)
				}
				seen[edge.Line] = true
			}
			if !seen[5] || !seen[9] {
				t.Errorf("calls=%#v", seen)
			}
		})
	}
}
