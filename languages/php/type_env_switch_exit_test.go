package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPReceiverTypeSwitchConditionalReturn keeps mixed fall-through paths unresolved.
func TestPHPReceiverTypeSwitchConditionalReturn(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function conditionalReturn($v, $flag) {
 $p = new A();
 switch ($v) {
 case 1: if ($flag) return; $p = new B();
 case 2: $p->ping(); break;
 default: $p->ping();
 }
 $p->ping();
}
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("switch-conditional-return.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "ping" && target.Name != "ping" {
					continue
				}
				seen[edge.Line]++
				if edge.Line == 9 {
					if target.TypeName != "a" || edge.Meta[basetypes.MetaReceiverType] != "a" {
						t.Errorf("line %d: expected A receiver, got target=%#v meta=%#v", edge.Line, target, edge.Meta)
					}
				} else if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("line %d: expected unresolved receiver, got target=%#v meta=%#v", edge.Line, target, edge.Meta)
				}
			}
			for _, line := range []int{8, 11} {
				if seen[line] != 1 {
					t.Errorf("line %d: calls=%d, want 1", line, seen[line])
				}
			}
			if seen[9] != 1 {
				t.Errorf("line 9: calls=%d, want 1", seen[9])
			}
		})
	}
}
