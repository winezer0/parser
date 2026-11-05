package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPRelativeScopedCallsKeepReceiverEvidence checks self, parent, and late static binding.
func TestPHPRelativeScopedCallsKeepReceiverEvidence(t *testing.T) {
	const source = `<?php
class A { static function ping($x) {} }
class B extends A {
    static function ping($x) {}
    function run($value) {
        self::ping($value);
        parent::ping($value);
        static::ping($value);
    }
}
`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("relative_scoped.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int]string{6: "b", 7: "a", 8: "*"}
			seen := map[int]bool{}
			calls := map[int]string{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls || want[edge.Line] == "" {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method != "ping" && target.Name != "ping" {
					continue
				}
				seen[edge.Line] = true
				calls[edge.Line] = edge.To
				if target.TypeName != want[edge.Line] {
					t.Errorf("line %d target=%#v, want %s", edge.Line, target, want[edge.Line])
				}
			}
			for line := range want {
				if !seen[line] {
					t.Errorf("missing call on line %d", line)
				}
			}
			arguments := map[int]int{}
			for _, edge := range result.Edges {
				if edge != nil && edge.Kind == basetypes.EdgeArgOf && calls[edge.Line] != "" {
					if edge.To != calls[edge.Line] || edge.Meta[basetypes.MetaArgIndex] != 1 {
						t.Errorf("line %d argument endpoint=%#v, want %q", edge.Line, edge, calls[edge.Line])
					}
					if edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate {
						arguments[edge.Line]++
					}
				}
			}
			for line := range want {
				if arguments[line] != 1 {
					t.Errorf("line %d arguments=%d", line, arguments[line])
				}
			}
		})
	}
}
