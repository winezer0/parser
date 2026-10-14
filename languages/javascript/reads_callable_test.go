package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSPropertyAccessRespectsCatchBindings keeps catch parameters from inheriting outer types.
func TestJSPropertyAccessRespectsCatchBindings(t *testing.T) {
	source := []byte(`class A { x = 0; } class B { x = 0; }
function run() {
    const p = new A();
    try { throw p; } catch (p) { p.x = 1; p = new B(); p.x = 2; }
    try { throw p; } catch ({p}) { p.x = 3; }
    try { throw p; } catch { p.x = 4; }
    p.x = 5;
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("catch_bindings.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					owner, _ := node.Meta[basetypes.MetaReceiver].(string)
					fields[owner] = node.ID
				}
			}
			want := map[int]string{4: "", 5: "", 6: fields["A"], 7: fields["A"]}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeWrites || basetypes.ToNodeFromID(edge.From).Name != "run" {
					continue
				}
				if _, ok := want[edge.Line]; !ok {
					continue
				}
				seen[edge.Line]++
				if edge.Line == 4 && seen[4] == 2 {
					if edge.To != fields["B"] {
						t.Errorf("second catch write = %q, want B.x", edge.To)
					}
					continue
				}
				if target := want[edge.Line]; target == "" {
					if !basetypes.IsUnresolvedTarget(edge.To) || edge.Meta[basetypes.MetaReceiverType] == "A" {
						t.Errorf("catch write inherited outer type: %#v", edge)
					}
				} else if edge.To != target {
					t.Errorf("line %d write = %q, want %q", edge.Line, edge.To, target)
				}
			}
			for line, count := range map[int]int{4: 2, 5: 1, 6: 1, 7: 1} {
				if seen[line] != count {
					t.Errorf("line %d writes = %d, want %d", line, seen[line], count)
				}
			}
		})
	}
}

// TestJSFunctionExpressionPropertyOwners assigns accesses to their actual callable.
func TestJSFunctionExpressionPropertyOwners(t *testing.T) {
	source := []byte(`class A { x = 0; }
function outer() {
    const p = new A();
    const obj = {entry: function() {
        p.x = 1;
        const nested = function() { p.x = 2; };
        p.x = 3;
    }};
    const callback = function() {
        p.x = 4;
        const arrow = () => { p.x = 5; };
    };
    p.x = 6;
}
const top = function() { const p = new A(); p.x = 7; };`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
		{name: "no_flow", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "selected_full_without_base", options: pipeline.ExtractOptions{
			DisabledStages:          map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
			EnabledStages:           map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
			FullValueFlowCandidates: []string{"outer"},
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("function_expression.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID string
			owners := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "A" {
					fieldID = node.ID
				}
				if node.Kind == basetypes.KindFunction && (node.Name == "outer" || node.Name == "entry") {
					owners[node.StartLine] = node.ID
				}
				if node.Kind == basetypes.KindClosure {
					owners[node.StartLine] = node.ID
				}
			}
			want := map[int]int{5: 4, 6: 6, 7: 4, 10: 9, 11: 11, 13: 2, 15: 15}
			for _, line := range want {
				if owners[line] == "" {
					t.Fatalf("missing callable owner at line %d: %#v", line, owners)
				}
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeWrites || edge.Line < 5 || edge.Line > 15 {
					continue
				}
				ownerLine, ok := want[edge.Line]
				if !ok {
					t.Errorf("unexpected field write: %#v", edge)
					continue
				}
				seen[edge.Line]++
				if edge.From != owners[ownerLine] || edge.To != fieldID || edge.SourceCol == 0 {
					t.Errorf("line %d property owner/target = %#v, want %q -> %q", edge.Line, edge, owners[ownerLine], fieldID)
				}
			}
			for line := range want {
				if seen[line] != 1 {
					t.Errorf("line %d writes = %d, want 1", line, seen[line])
				}
			}
		})
	}
}

// TestJSFunctionExpressionDoesNotInheritThis distinguishes ordinary functions from arrows.
func TestJSFunctionExpressionDoesNotInheritThis(t *testing.T) {
	source := []byte(`class A {
    x = 0;
    run() {
        const callback = function() { this.x = 1;
            const nested = () => { this.x = 2; };
        };
        const arrow = () => { this.x = 3; };
    }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("function_this.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID string
			owners := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "A" {
					fieldID = node.ID
				}
				if node.Kind == basetypes.KindClosure {
					owners[node.StartLine] = node.ID
				}
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeWrites || (edge.Line != 4 && edge.Line != 5 && edge.Line != 7) {
					continue
				}
				seen[edge.Line] = true
				if edge.From != owners[edge.Line] {
					t.Errorf("line %d owner = %q, want %q", edge.Line, edge.From, owners[edge.Line])
				}
				if (edge.Line == 4 || edge.Line == 5) && (!basetypes.IsUnresolvedTarget(edge.To) || edge.Meta[basetypes.MetaReceiverType] == "A") {
					t.Errorf("function expression inherited lexical this: %#v", edge)
				}
				if edge.Line == 7 && edge.To != fieldID {
					t.Errorf("arrow lost lexical this: %#v", edge)
				}
			}
			if !seen[4] || !seen[5] || !seen[7] {
				t.Errorf("missing writes: %v", seen)
			}
		})
	}
}

// TestJSTopLevelArrowPropertyFacts checks closure ownership without a containing function.
func TestJSTopLevelArrowPropertyFacts(t *testing.T) {
	source := []byte(`class Box { x = 0; }
const box = new Box();
const read = () => box.x;
const write = () => { box.x = 1; };`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
		{name: "no_flow", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("top_level_arrows.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID string
			owners := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fieldID = node.ID
				}
				if node.Kind == basetypes.KindClosure && (node.StartLine == 3 || node.StartLine == 4) {
					owners[node.StartLine] = node.ID
				}
			}
			if fieldID == "" || owners[3] == "" || owners[4] == "" {
				t.Fatalf("missing field or top-level closures: field=%q owners=%#v", fieldID, owners)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				if edge.Line != 3 && edge.Line != 4 {
					continue
				}
				seen[edge.Line]++
				wantKind := basetypes.EdgeReads
				if edge.Line == 4 {
					wantKind = basetypes.EdgeWrites
				}
				if edge.Kind != wantKind || edge.From != owners[edge.Line] || edge.To != fieldID || edge.SourceCol == 0 {
					t.Errorf("top-level arrow property = %#v, want %s from %q to %q", edge, wantKind, owners[edge.Line], fieldID)
				}
			}
			if seen[3] != 1 || seen[4] != 1 {
				t.Errorf("read/write facts = %#v, want one each", seen)
			}
		})
	}
}
