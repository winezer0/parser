package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpMemberUpdateDirections separates unary reads from actual increment writes.
func TestCSharpMemberUpdateDirections(t *testing.T) {
	const source = `class Box { public int Value; }
class Use {
 void Run(Box box) {
  ++box.Value;
  box.Value--;
  var negated = -box.Value;
  box.Value += 1;
 }
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("updates.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		var owner, field string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindMethod && node.Name == "Run" {
				owner = node.ID
			}
			if node.Kind == basetypes.KindField && node.Name == "Value" {
				field = node.ID
			}
		}
		if owner == "" || field == "" {
			t.Fatal("missing owner or field")
		}
		for _, line := range []int{4, 5, 6, 7} {
			counts := map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if edge.Line == line && (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites) {
					if edge.From != owner || edge.To != field {
						t.Errorf("access=%+v", edge)
					}
					counts[edge.Kind]++
				}
			}
			writes := 1
			if line == 6 {
				writes = 0
			}
			if counts[basetypes.EdgeReads] != 1 || counts[basetypes.EdgeWrites] != writes {
				t.Errorf("line=%d directions=%v", line, counts)
			}
		}
	}
}
