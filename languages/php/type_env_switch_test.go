package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPReceiverTypeSwitchJoin checks case-local receiver evidence in all flow modes.
func TestPHPReceiverTypeSwitchJoin(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function choice($v) {
 $p = new A();
 switch ($v) {
 case 1: $p = new B(); $p->ping(); break;
 case 2: $p->ping(); break;
 default: $p->ping();
 }
 $p->ping();
}
function noDefault($v) {
 $p = new A();
 switch ($v) {
 case 1: $p = new B(); break;
 }
 $p->ping();
}
function fall($v) {
 $p = new A();
 switch ($v) {
 case 1: $p = new B();
 case 2: $p->ping(); break;
 default: $p->ping();
 }
 $p->ping();
}
function same($v) {
 $p = new A();
 switch ($v) {
 case 1: $p = new B(); break;
 default: $p = new B();
 }
 $p->ping();
}
function nested($x, $y) {
 $p = new A();
 switch ($x) {
 case 1:
  switch ($y) {
  case 1: $p = new B(); break;
  default: $p = new A();
  }
  $p->ping(); break;
 default: $p->ping();
 }
 $p->ping();
}
function firstDefault($v) {
 $p = new A();
 switch ($v) {
 default: $p = new B(); break;
 case 1: $p->ping(); break;
 }
 $p->ping();
}
function conditionalExit($v, $flag) {
 $p = new A();
 switch ($v) {
 case 1: if ($flag) break; $p = new B();
 case 2: $p->ping(); break;
 default: $p->ping();
 }
 $p->ping();
}
`
	want := map[int]string{7: "B", 8: "A", 9: "A", 11: "", 18: "", 24: "", 25: "A", 27: "", 35: "B", 45: "", 46: "A", 48: "", 54: "A", 56: "", 62: "", 63: "A", 65: ""}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("switch.php", []byte(source), nil)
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
				receiver, ok := want[edge.Line]
				if !ok {
					continue
				}
				seen[edge.Line]++
				if receiver == "" {
					if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
						t.Errorf("line %d: expected unresolved call, got target=%#v meta=%#v", edge.Line, target, edge.Meta)
					}
				} else if target.TypeName != receiver || edge.Meta[basetypes.MetaReceiverType] != receiver {
					t.Errorf("line %d: expected %s, got target=%#v meta=%#v", edge.Line, receiver, target, edge.Meta)
				}
			}
			for line := range want {
				if seen[line] != 1 {
					t.Errorf("line %d: calls=%d, want 1", line, seen[line])
				}
			}
		})
	}
}

// TestPHPReceiverTypeSwitchReturnArm keeps a returning case isolated from later paths.
func TestPHPReceiverTypeSwitchReturnArm(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function returnCase($v) {
 $p = new A();
 switch ($v) {
 case 1: $p = new B(); return;
 case 2: $p->ping(); break;
 default: $p->ping();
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("switch-return.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method == "ping" || target.Name == "ping" {
					seen[edge.Line]++
					if target.TypeName != "A" || edge.Meta[basetypes.MetaReceiverType] != "A" {
						t.Errorf("line %d: expected A receiver, got target=%#v meta=%#v", edge.Line, target, edge.Meta)
					}
				}
			}
			for _, line := range []int{8, 9, 11} {
				if seen[line] != 1 {
					t.Errorf("line %d: calls=%d, want 1", line, seen[line])
				}
			}
			if len(seen) != 3 {
				t.Errorf("call sites=%v, want lines 8, 9, 11", seen)
			}
		})
	}
}

// TestPHPReceiverTypeSwitchThrowArm keeps a throwing case out of later joins.
func TestPHPReceiverTypeSwitchThrowArm(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function throwCase($v) {
 $p = new A();
 switch ($v) {
 case 1: $p = new B(); throw new Exception();
 case 2: $p->ping(); break;
 default: $p->ping();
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("switch-throw.php", []byte(source), nil)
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
				if target.TypeName != "A" || edge.Meta[basetypes.MetaReceiverType] != "A" {
					t.Errorf("line %d: expected A receiver, got target=%#v meta=%#v", edge.Line, target, edge.Meta)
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
