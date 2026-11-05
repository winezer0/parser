package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPMatchValueFlowCallEndpoints checks call and value-flow alignment.
func TestPHPMatchValueFlowCallEndpoints(t *testing.T) {
	const source = `<?php
class A { function sink($x) {} }
class B { function sink($x) {} }
function run($v) {
 $p = new A();
 match ($v) {
  1 => ($p = new B()),
  default => $p->sink(5),
 };
 $q = $p->sink(6);
}
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("match_flow.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			calls := map[int]*basetypes.Edge{}
			arguments := map[int][]*basetypes.Edge{}
			returnCount := 0
			var returnEdge *basetypes.Edge
			for _, edge := range result.Edges {
				if edge == nil || edge.Line != 8 && edge.Line != 10 {
					continue
				}
				switch edge.Kind {
				case basetypes.EdgeCalls:
					target := basetypes.ToNodeFromID(edge.To)
					if target.Method == "sink" || target.Name == "sink" {
						calls[edge.Line] = edge
					}
				case basetypes.EdgeArgOf:
					if target := basetypes.ToNodeFromID(edge.To); target.Method == "sink" || target.Name == "sink" {
						arguments[edge.Line] = append(arguments[edge.Line], edge)
					}
				case basetypes.EdgeReturnsTo:
					if edge.Line == 10 {
						if phpConservativeResult(t, edge) {
							continue
						}
						returnCount++
						returnEdge = edge
					}
				}
			}
			for line, want := range map[int]string{8: "a", 10: "*"} {
				call := calls[line]
				if call == nil || basetypes.ToNodeFromID(call.To).TypeName != want || len(arguments[line]) != 1 {
					t.Errorf("line %d call=%#v args=%#v, want %s.sink", line, call, arguments[line], want)
					continue
				}
				arg := arguments[line][0]
				if basetypes.ToNodeFromID(arg.To).TypeName != want || arg.SourceCol != call.SourceCol || arg.Meta[basetypes.MetaArgIndex] != 1 {
					t.Errorf("line %d argument=%#v, want %s.sink at call column %d", line, arg, want, call.SourceCol)
				}
			}
			if returnCount != 1 || returnEdge == nil || calls[10] == nil || returnEdge.From != calls[10].To || returnEdge.SourceCol != calls[10].SourceCol {
				t.Errorf("returns_to=%#v count=%d, want post-match call endpoint %#v", returnEdge, returnCount, calls[10])
			}
		})
	}
}
