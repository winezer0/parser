package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPUnhandledMatchCatchKeepsReceiverUncertain checks the exceptional join.
func TestPHPUnhandledMatchCatchKeepsReceiverUncertain(t *testing.T) {
	const source = `<?php
class A { function ping() {} }
class B { function ping() {} }
function run($v) {
 $p = new A();
 try {
  match ($v) { 1 => ($p = new B()) };
 } catch (\UnhandledMatchError $e) {
  $p->ping();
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("match_catch.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 9 && edge.Line != 11 {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Name != "ping" && target.Method != "ping" {
					continue
				}
				seen[edge.Line]++
				if target.TypeName != "*" || edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Errorf("line %d: match catch falsely confirmed: target=%#v meta=%#v", edge.Line, target, edge.Meta)
				}
			}
			if seen[9] != 1 || seen[11] != 1 {
				t.Errorf("calls=%#v, want one catch and one post-try call", seen)
			}
		})
	}
}
