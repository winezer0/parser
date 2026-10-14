package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPReceiverTypeMatchJoin checks that match-arm effects do not leak.
func TestPHPReceiverTypeMatchJoin(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function choose($v) {
 $p = new A();
 match ($v) {
  1 => ($p = new B()),
  default => $p->ping(),
 };
 $p->ping();
}
function same($v) {
 $p = new A();
 match ($v) {
  1 => ($p = new B()),
  default => ($p = new B()),
 };
 $p->ping();
}
function condition($v) {
 $p = new A();
 match ($v) {
  ($v === 1 && ($p = new B())) => 0,
  default => $p->ping(),
 };
 $p->ping();
}
function withoutDefault($v) {
 $p = new A();
 match ($v) {
  1 => ($p = new B()),
 };
 $p->ping();
}
function subject() {
 $p = new A();
 match (($p = new B())) {
  default => $p->ping(),
 };
 $p->ping();
}
`
	want := map[int]string{8: "A", 10: "", 18: "B", 24: "", 26: "", 33: "B", 38: "B", 40: "B"}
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("match.php", []byte(source), nil)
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

// TestPHPMatchFieldAccessFacts checks field ownership and access direction.
func TestPHPMatchFieldAccessFacts(t *testing.T) {
	const source = `<?php
class A { public int $x; }
class B { public int $x; }
function run($v) {
 $p = new A();
 match ($v) {
  1 => ($p = new B()),
  default => ($p->x = 1),
 };
 $p->x;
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("match_field.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			ownerID := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					ownerID = node.ID
				}
			}
			if ownerID == "" {
				t.Fatal("missing run owner")
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites || edge.Line != 8 && edge.Line != 10 {
					continue
				}
				seen[edge.Line]++
				field := basetypes.ToNodeFromID(edge.To)
				wantKind, wantCol, wantType := basetypes.EdgeWrites, 15, "A"
				if edge.Line == 10 {
					wantKind, wantCol, wantType = basetypes.EdgeReads, 2, "$p"
				}
				if edge.Kind != wantKind || edge.From != ownerID || edge.SourceFile != "match_field.php" || edge.SourceCol != wantCol || field.NodeKind != basetypes.KindField || field.Name != "x" || field.TypeName != wantType {
					t.Errorf("line %d field fact=%#v target=%#v", edge.Line, edge, field)
				}
				if wantType == "A" && edge.Meta[basetypes.MetaReceiverType] != "A" || wantType == "$p" && edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("line %d receiver meta=%#v", edge.Line, edge.Meta)
				}
			}
			if seen[8] != 1 || seen[10] != 1 {
				t.Errorf("field facts=%#v, want one write and one read", seen)
			}
		})
	}
}

// TestPHPMatchDefaultBeforeConditions keeps later condition effects uncertain.
func TestPHPMatchDefaultBeforeConditions(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function run($v) {
 $p = new A();
 match ($v) {
  default => $p->ping(),
  ($v === 1 && ($p = new B())) => 0,
 };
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("match_default_first.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 7 && edge.Line != 10 {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "ping" && target.Name != "ping" {
					continue
				}
				seen[edge.Line]++
				if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("line %d: falsely confirmed match call: target=%#v meta=%#v", edge.Line, target, edge.Meta)
				}
			}
			if seen[7] != 1 || seen[10] != 1 {
				t.Errorf("calls=%#v, want one call at each site", seen)
			}
		})
	}
}
