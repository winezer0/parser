package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPReceiverTypeControlFlowJoin(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function branch($flag) {
 $p = new A();
 if ($flag) { $p = new B(); $p->ping(); }
 else { $p->ping(); }
 $p->ping();
}
function same($flag) {
 $p = new A();
 if ($flag) { $p = new B(); }
 else { $p = new B(); }
 $p->ping();
}
function loop($flag) {
 $p = new A();
 while ($flag) { $p = new B(); $p->ping(); }
 $p->ping();
}
function stableLoop($flag) {
 $p = new A();
 while ($flag) { $p = new A(); }
 $p->ping();
}
function stableBranch($flag) {
 $p = new A();
 if ($flag) { $p = new A(); }
 $p->ping();
}
function forLoop($flag) {
 $p = new A();
 for (; $flag;) { $p = new B(); }
 $p->ping();
}
function eachLoop($items) {
 $p = new A();
 foreach ($items as $item) { $p = new B(); }
 $p->ping();
}
function trial() {
 $p = new A();
 try { $p = new B(); $p->ping(); throw new Exception(); }
 catch (Exception $e) { $p->ping(); }
 $p->ping();
}
function headerFlow($flag) {
 $p = new A();
 while ($flag && ($p = new B())) { break; }
 $p->ping();
}
function updateFlow($flag) {
 $p = new A();
 for (; $flag; $p = new B()) {}
 $p->ping();
}
`
	want := map[int]string{6: "B", 7: "A", 8: "", 14: "B", 18: "B", 19: "", 24: "A", 29: "A", 34: "", 39: "", 43: "B", 44: "", 45: "", 50: "", 55: ""}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("join.php", []byte(source), nil)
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
