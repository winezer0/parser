package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaGenericSuperclassField checks type evidence through a parameterized parent.
func TestJavaGenericSuperclassField(t *testing.T) {
	const source = `class Base<T> { protected int x; }
class Child extends Base<String> {
 int run() { return this.x; }
}`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("generic-parent.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			fieldID, childID, reads := "", "", 0
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Base" {
					fieldID = node.ID
				}
				if node.Kind == basetypes.KindType && node.Name == "Child" {
					childID = node.ID
				}
			}
			if fieldID == "" || childID == "" {
				t.Fatalf("missing Base.x or Child: field=%q child=%q", fieldID, childID)
			}
			extends := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.Line == 3 && edge.To == fieldID {
					reads++
				}
				if edge.Kind == basetypes.EdgeExtends && edge.From == childID && basetypes.ToNodeFromID(edge.To).Name == "Base" {
					extends = true
				}
			}
			if reads != 1 || !extends {
				t.Errorf("inherited reads=%d, extends=%v", reads, extends)
			}
		})
	}
}
