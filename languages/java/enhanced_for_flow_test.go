package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaEnhancedForFieldArgument binds the loop variable within its body.
func TestJavaEnhancedForFieldArgument(t *testing.T) {
	source := []byte(`class Box { int x; }
class Other { int x; }
class Use {
  void sink(int value) {}
  void run(Box[] items) {
    Other p = new Other();
    for (Box p : items) { sink(p.x); }
    sink(p.x);
  }
}`)
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(opts).Extract("enhanced_for.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var boxField, otherField string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "x" {
			if n.TypeName == "Box" {
				boxField = n.ID
			}
			if n.TypeName == "Other" {
				otherField = n.ID
			}
		}
	}
	if boxField == "" || otherField == "" {
		t.Fatalf("missing field identities: %q %q", boxField, otherField)
	}
	seen := map[int]string{}
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeArgOf || (e.Line != 7 && e.Line != 8) {
			continue
		}
		if basetypes.ToNodeFromID(e.To).Name == "sink" {
			if seen[e.Line] != "" {
				t.Fatalf("duplicate field source at line %d", e.Line)
			}
			seen[e.Line] = e.From
		}
	}
	if seen[7] != javaAccessReadID(t, result, 7, "x") || seen[8] != javaAccessReadID(t, result, 8, "x") {
		t.Fatalf("field argument sources = %#v, want Box.x then Other.x", seen)
	}
}
