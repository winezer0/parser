package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPReceiverTypeTryFinally keeps mixed exceptional paths unresolved.
func TestPHPReceiverTypeTryFinally(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function tryFinally($flag) {
 $p = new A();
 try {
  if ($flag) { $p = new B(); throw new Exception(); }
  $p->ping();
 } catch (Exception $e) {
  $p->ping();
 } finally {
  $p->ping();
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("try-finally.php", []byte(source), nil)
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
				if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("line %d: expected unresolved receiver, got target=%#v meta=%#v", edge.Line, target, edge.Meta)
				}
			}
			for _, line := range []int{8, 10, 12, 14} {
				if seen[line] != 1 {
					t.Errorf("line %d: calls=%d, want 1", line, seen[line])
				}
			}
		})
	}
}
