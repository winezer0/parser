package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPSwitchCaseConditionEffects keeps earlier label writes uncertain.
func TestPHPSwitchCaseConditionEffects(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function run($v, $flag) {
 $p = new A();
 switch ($v) {
 case ($flag && ($p = new B())): break;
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("switch_label.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 8 && edge.Line != 9 && edge.Line != 11 {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Name != "ping" && target.Method != "ping" {
					continue
				}
				seen[edge.Line]++
				if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("line %d: falsely confirmed switch call: target=%#v meta=%#v", edge.Line, target, edge.Meta)
				}
			}
			for _, line := range []int{8, 9, 11} {
				if seen[line] != 1 {
					t.Errorf("line %d: calls=%d, want 1", line, seen[line])
				}
			}
		})
	}
}

// TestPHPSwitchDefaultBeforeLabels accounts for labels checked before fallback.
func TestPHPSwitchDefaultBeforeLabels(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function run($v, $flag) {
 $p = new A();
 switch ($v) {
 default: $p->ping(); break;
 case ($flag && ($p = new B())): break;
 }
 $p->ping();
}
`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("switch_default_first.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 7 && edge.Line != 10 {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Name != "ping" && target.Method != "ping" {
					continue
				}
				seen[edge.Line]++
				if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("line %d: falsely confirmed default-first call: target=%#v meta=%#v", edge.Line, target, edge.Meta)
				}
			}
			if seen[7] != 1 || seen[10] != 1 {
				t.Errorf("calls=%#v, want one call at each site", seen)
			}
		})
	}
}
