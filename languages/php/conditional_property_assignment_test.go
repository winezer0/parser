package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPConditionalConstructorAssignmentStaysUnresolved checks incomplete initialization evidence.
func TestPHPConditionalConstructorAssignmentStaysUnresolved(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class Holder {
    private $service;
    function __construct($flag) {
        if ($flag) { $this->service = new A(); }
    }
    function run() { $this->service->ping(); }
}

`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("conditional_property.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 8 {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "ping" && target.Name != "ping" {
					continue
				}
				found = true
				if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("conditional type confirmed: %#v meta=%#v", target, edge.Meta)
				}
			}
			if !found {
				t.Error("missing ping call")
			}
		})
	}
}

// TestPHPDefiniteConstructorWriteOverridesEarlierBranches checks source order after conditional writes.
func TestPHPDefiniteConstructorWriteOverridesEarlierBranches(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
class Holder {
    private $service;
    function __construct($flag) {
        if ($flag) { $this->service = new A(); }
        $this->service = new B();
    }
    function run() { $this->service->ping(); }
}
`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewPHPExtractorWithOptions(options).Extract("definite_property.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, edge := range result.Edges {
			if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 10 {
				continue
			}
			target := basetypes.ToNodeFromID(edge.To)
			if target.Method != "ping" && target.Name != "ping" {
				continue
			}
			found = true
			if target.TypeName != "b" {
				t.Errorf("definite receiver=%#v", target)
			}
		}
		if !found {
			t.Error("missing ping call")
		}
	}
}
