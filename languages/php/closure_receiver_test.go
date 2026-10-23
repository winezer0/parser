package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPClosureCaptureReceiverScope checks captured and locally rebound receiver evidence.
func TestPHPClosureCaptureReceiverScope(t *testing.T) {
	const source = `<?php
class A { public $x; function ping() {} }
class B { public $x; function ping() {} }
function outer() {
 $p = new A();
 $fn = function() use ($p) {
  $p->x = 1;
  $p->ping();
  $p = new B();
  $p->x = 2;
 };
 $p->x = 3;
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("capture_receiver.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var outerID, closureID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "outer" {
					outerID = node.ID
				}
				if node.Kind == basetypes.KindClosure && node.StartLine == 6 {
					closureID = node.ID
				}
			}
			if outerID == "" || closureID == "" {
				t.Fatalf("missing outer/closure: %q/%q", outerID, closureID)
			}
			want := map[int]struct {
				owner, receiver string
				col             int
			}{
				7:  {closureID, "a", 3},
				10: {closureID, "b", 3},
				12: {outerID, "a", 2},
			}
			seen := map[int]int{}
			calls, captures := 0, 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeWrites {
					if expected, ok := want[edge.Line]; ok {
						seen[edge.Line]++
						if edge.From != expected.owner || edge.SourceCol != expected.col || edge.Meta[basetypes.MetaReceiverType] != expected.receiver || basetypes.ToNodeFromID(edge.To).TypeName != expected.receiver {
							t.Errorf("line %d write=%#v, want %#v", edge.Line, edge, expected)
						}
					}
				}
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 8 && edge.From == closureID {
					calls++
					if edge.Meta[basetypes.MetaReceiverType] != "a" {
						t.Errorf("captured call receiver=%#v, want A", edge.Meta)
					}
				}
				if edge.Kind == basetypes.EdgeCaptures && edge.From == closureID && edge.Meta[basetypes.MetaCapturedVar] == "p" {
					captures++
				}
			}
			for line := range want {
				if seen[line] != 1 {
					t.Errorf("line %d writes=%d, want 1", line, seen[line])
				}
			}
			if calls != 1 || captures != 1 {
				t.Errorf("calls/captures=%d/%d, want 1/1", calls, captures)
			}
		})
	}
}

// TestPHPClosureNestedAndReferenceCapture keeps nested capture boundaries explicit.
func TestPHPClosureNestedAndReferenceCapture(t *testing.T) {
	cases := []struct {
		name, useClause, want string
	}{
		{"nested_explicit", "use ($p)", "a"},
		{"nested_implicit", "", ""},
		{"nested_by_reference", "use (&$p)", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("<?php\nclass A { public $x; }\nfunction outer() {\n $p = new A();\n $fn = function() use ($p) {\n  $inner = function() " + tc.useClause + " {\n   $p->x = 1;\n  };\n };\n}\n")
			result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("nested_capture.php", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			writes := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeWrites || edge.Line != 7 {
					continue
				}
				writes++
				if edge.Meta[basetypes.MetaReceiverType] != nil && tc.want == "" || tc.want != "" && edge.Meta[basetypes.MetaReceiverType] != tc.want {
					t.Errorf("nested receiver=%#v, want %q", edge.Meta, tc.want)
				}
			}
			if writes != 1 {
				t.Errorf("nested writes=%d, want 1", writes)
			}
		})
	}
}

// TestPHPArrowCaptureReceiverType checks by-value capture at arrow creation.
func TestPHPArrowCaptureReceiverType(t *testing.T) {
	const source = `<?php
class A { public $x; }
class B { public $x; }
function outer() {
 $p = new A();
 $first = fn() => $p->x;
 $p = new B();
 $p->x = 1;
 $shadow = fn(B $p) => $p->x;
 $nested = fn() => fn() => $p->x;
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
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("arrow_receiver.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int]string{6: "a", 9: "b", 10: "b"}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeReads {
					continue
				}
				receiver, ok := want[edge.Line]
				if !ok || basetypes.ToNodeFromID(edge.To).Name != "x" {
					continue
				}
				seen[edge.Line]++
				if edge.Meta[basetypes.MetaReceiverType] != receiver || basetypes.ToNodeFromID(edge.To).TypeName != receiver {
					t.Errorf("line %d read=%#v, want receiver %s", edge.Line, edge, receiver)
				}
			}
			for line := range want {
				if seen[line] != 1 {
					t.Errorf("line %d reads=%d, want 1", line, seen[line])
				}
			}
		})
	}
}
