package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPUnknownConstructorReassignmentClearsReceiverType checks last-write evidence.
func TestPHPUnknownConstructorReassignmentClearsReceiverType(t *testing.T) {
	const source = `<?php
class A { public function execute() {} }
class Subject {
    private $service;
    public function __construct($unknown) {
        $this->service = new A();
        $this->service = $unknown;
    }
    public function run() { $this->service->execute(); }
}
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("assignment.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var calls int
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "execute" && target.Name != "execute" {
					continue
				}
				if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Fatalf("stale constructor type: target=%#v meta=%#v", target, edge.Meta)
				}
				calls++
			}
			if calls != 1 {
				t.Fatalf("execute calls=%d", calls)
			}
		})
	}
}
