package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaExpressionArgumentsPreserveSources checks nested source expressions.
func TestJavaExpressionArgumentsPreserveSources(t *testing.T) {
	const source = `class Box { int x; }
class Use {
 void sink(Object value) {}
 void run(Box box) {
  sink((box.x));
  sink(box instanceof Box);
  sink(box.x + 1);
 }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("expression-arguments.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldID, paramID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Box" {
			fieldID = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "box" {
			paramID = node.ID
		}
	}
	if fieldID == "" || paramID == "" {
		t.Fatalf("missing field=%q param=%q", fieldID, paramID)
	}
	want := map[int]string{5: javaAccessReadID(t, result, 5, "x"), 6: paramID, 7: javaAccessReadID(t, result, 7, "x")}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || want[edge.Line] == "" || edge.From != want[edge.Line] {
			continue
		}
		seen[edge.Line] = true
	}
	for line := range want {
		if !seen[line] {
			t.Errorf("line %d lacks expected argument source %q", line, want[line])
		}
	}
}
