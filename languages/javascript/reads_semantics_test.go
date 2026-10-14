package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSPropertyAccessDirections covers compound writes, static keys, and dynamic keys.
func TestJSPropertyAccessDirections(t *testing.T) {
	source := []byte(`class Box { x = 0; method() {} }
function run(key) {
    const p = new Box();
    const first = p.x;
    p.x += 1;
    p.x++;
    p['x'] = 2;
    const second = p['x'];
    p[key] = 3;
    p.method();
}
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("directions.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var fieldID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Box" {
					fieldID = node.ID
				}
			}
			if fieldID == "" {
				t.Fatal("missing Box.x")
			}
			reads, writes, dynamic := 0, 0, 0
			for _, edge := range result.Edges {
				if basetypes.ToNodeFromID(edge.From).Name != "run" {
					continue
				}
				if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				if edge.SourceCol == 0 {
					t.Errorf("property edge missing column: %#v", edge)
				}
				if edge.To == fieldID {
					if edge.Kind == basetypes.EdgeReads {
						reads++
					} else {
						writes++
					}
					continue
				}
				if edge.Kind == basetypes.EdgeWrites && edge.Line == 9 && basetypes.IsUnresolvedTarget(edge.To) {
					if edge.Meta[basetypes.MetaDynKey] != "key" || edge.Meta[basetypes.MetaDynamicKeyKind] != string(basetypes.DynamicKeyUnknown) {
						t.Errorf("dynamic key evidence = %#v", edge.Meta)
					}
					dynamic++
					continue
				}
				t.Errorf("unexpected property edge: %#v", edge)
			}
			if reads != 4 || writes != 3 || dynamic != 1 {
				t.Errorf("reads=%d writes=%d dynamic=%d, want 4/3/1", reads, writes, dynamic)
			}
		})
	}
}

// TestJSPropertyTypeEvidenceFollowsDeclarationOrder prevents future or stale types.
func TestJSPropertyTypeEvidenceFollowsDeclarationOrder(t *testing.T) {
	source := []byte(`class A { x = 0; } class B { x = 0; }
function run() {
    const early = p.x;
    let p = new A();
    p.x = 1;
    p = new B();
    p.x = 2;
}
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("order.js", source, nil)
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
		want := map[int]string{5: fields["A"], 7: fields["B"]}
		for _, edge := range result.Edges {
			if basetypes.ToNodeFromID(edge.From).Name != "run" {
				continue
			}
			if edge.Kind == basetypes.EdgeReads && edge.Line == 3 {
				if !basetypes.IsUnresolvedTarget(edge.To) || edge.To == fields["A"] || edge.To == fields["B"] {
					t.Errorf("early read claimed future type: %#v", edge)
				}
			}
			if edge.Kind == basetypes.EdgeWrites {
				if target, ok := want[edge.Line]; ok {
					if edge.To != target {
						t.Errorf("line %d target = %q, want %q", edge.Line, edge.To, target)
					}
					delete(want, edge.Line)
				}
			}
		}
		if len(want) != 0 {
			t.Errorf("missing writes: %v", want)
		}
	}
}
