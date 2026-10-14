package javascript

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSPropertyWritesKeepSameLineFunctionOwners rejects cross-function receiver pollution.
func TestJSPropertyWritesKeepSameLineFunctionOwners(t *testing.T) {
	source := []byte(`class A { x = 0; } class B { x = 0; }
function first() { const p = new A(); p.x = 1; } function second() { const p = new B(); p.x = 2; }
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("same_line.js", source, nil)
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
			want := map[string]string{"first": "A", "second": "B"}
			counts := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeWrites {
					continue
				}
				caller := basetypes.ToNodeFromID(edge.From).Name
				owner, ok := want[caller]
				if !ok {
					continue
				}
				counts[caller]++
				if edge.To != fields[owner] || edge.Meta[basetypes.MetaReceiverType] != owner || edge.SourceCol == 0 {
					t.Errorf("%s write = %#v, want %s.x with source column", caller, edge, owner)
				}
			}
			for caller := range want {
				if counts[caller] != 1 {
					t.Errorf("%s writes = %d, want 1", caller, counts[caller])
				}
			}
		})
	}
}

// TestJSPropertyWritesRespectNestedShadows checks receiver identity before, inside, and after a block.
func TestJSPropertyWritesRespectNestedShadows(t *testing.T) {
	source := []byte(`class A { x = 0; } class B { x = 0; }
function run() { const p = new A(); p.x = 1; { const p = new B(); p.x = 2; } p.x = 3; }
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("shadow.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		fields := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "x" {
				owner, _ := node.Meta[basetypes.MetaReceiver].(string)
				fields[node.ID] = owner
			}
		}
		type access struct {
			col   int
			owner string
		}
		var writes []access
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeWrites && basetypes.ToNodeFromID(edge.From).Name == "run" {
				writes = append(writes, access{col: edge.SourceCol, owner: fields[edge.To]})
			}
		}
		sort.Slice(writes, func(i, j int) bool { return writes[i].col < writes[j].col })
		if len(writes) != 3 {
			t.Fatalf("writes = %#v, want A/B/A", writes)
		}
		for i, owner := range []string{"A", "B", "A"} {
			if writes[i].owner != owner || writes[i].col == 0 {
				t.Errorf("write %d = %#v, want %s with source column", i, writes[i], owner)
			}
		}
	}
}

// TestJSPropertyAccessInsideClosurePreservesOwner keeps captured accesses on the closure.
func TestJSPropertyAccessInsideClosurePreservesOwner(t *testing.T) {
	source := []byte(`class A { x = 0; }
function run() {
    const p = new A();
    const callback = () => { p.x = 1; return p.x; };
    callback();
}
`)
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
			FullValueFlowCandidates: []string{"run"},
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("closure_access.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID, closureID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "A" {
					fieldID = node.ID
				}
				if node.Kind == basetypes.KindClosure {
					closureID = node.ID
				}
			}
			if fieldID == "" || closureID == "" {
				t.Fatalf("missing field or closure: field=%q closure=%q", fieldID, closureID)
			}
			counts := map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				if edge.To == fieldID {
					if edge.From != closureID || edge.SourceCol == 0 {
						t.Errorf("field edge has wrong owner or position: %#v", edge)
					}
					counts[edge.Kind]++
				}
			}
			if counts[basetypes.EdgeReads] != 1 || counts[basetypes.EdgeWrites] != 1 {
				t.Errorf("closure field edges = %#v, want one read and one write", counts)
			}
		})
	}
}

// TestJSPropertyAccessRespectsForScope rejects receiver types after loop bindings expire.
func TestJSPropertyAccessRespectsForScope(t *testing.T) {
	source := []byte(`class A { x = 0; } class B { x = 0; }
function run() {
    const p = new A();
    for (let p = new B(); false;) { p.x = 1; }
    p.x = 2;
}
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("loop.js", source, nil)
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
		want := map[int]string{4: fields["B"], 5: fields["A"]}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeWrites || basetypes.ToNodeFromID(edge.From).Name != "run" {
				continue
			}
			if target, ok := want[edge.Line]; ok {
				if edge.To != target {
					t.Errorf("line %d target = %q, want %q", edge.Line, edge.To, target)
				}
				delete(want, edge.Line)
			}
		}
		if len(want) != 0 {
			t.Errorf("missing loop writes: %v", want)
		}
	}
}

// TestJSPropertyAccessRespectsDestructuring prevents outer receiver evidence from leaking through patterns.
func TestJSPropertyAccessRespectsDestructuring(t *testing.T) {
	source := []byte(`class A { x = 0; }
const p = new A();
function parameter({p}) { p.x = 1; }
function local(value) { const {p} = value; p.x = 2; }
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("destructuring.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeWrites {
				continue
			}
			owner := basetypes.ToNodeFromID(edge.From).Name
			if owner != "parameter" && owner != "local" {
				continue
			}
			seen[owner] = true
			if !basetypes.IsUnresolvedTarget(edge.To) || edge.Meta[basetypes.MetaReceiverType] == "A" {
				t.Errorf("%s inherited outer type: %#v", owner, edge)
			}
		}
		if !seen["parameter"] || !seen["local"] {
			t.Errorf("missing destructured writes: %v", seen)
		}
	}
}

// TestJSAnonymousArrowPropertyFactsUseClosureOwner covers lexical this without a value-flow stage.
func TestJSAnonymousArrowPropertyFactsUseClosureOwner(t *testing.T) {
	source := []byte(`class Box {
    x = 0;
    run(key) {
        [1].forEach(() => { this.x += 1; this[key] = 2; });
    }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "no_flow", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
		{name: "selected_full_without_base", options: pipeline.ExtractOptions{
			DisabledStages:          map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
			EnabledStages:           map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
			FullValueFlowCandidates: []string{"run"},
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("anonymous_arrow.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var closureID, fieldID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure {
					closureID = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Box" {
					fieldID = node.ID
				}
			}
			if closureID == "" || fieldID == "" {
				t.Fatalf("missing closure/field: %q %q", closureID, fieldID)
			}
			counts := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				if edge.To != fieldID && edge.Meta[basetypes.MetaDynKey] != "key" {
					continue
				}
				if edge.From != closureID || edge.SourceCol == 0 {
					t.Errorf("wrong owner or position: %#v", edge)
				}
				if edge.Meta[basetypes.MetaDynKey] == "key" {
					if !basetypes.IsUnresolvedTarget(edge.To) || edge.Meta[basetypes.MetaReceiverType] != "Box" {
						t.Errorf("dynamic key = %#v", edge)
					}
					counts["dynamic"]++
				} else {
					counts[string(edge.Kind)]++
				}
			}
			if counts[string(basetypes.EdgeReads)] != 1 || counts[string(basetypes.EdgeWrites)] != 1 || counts["dynamic"] != 1 {
				t.Errorf("property counts = %#v, want one read/write/dynamic", counts)
			}
		})
	}
}
