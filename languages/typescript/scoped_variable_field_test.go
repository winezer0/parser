package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSSameNameClassesKeepVariableFieldReadsScoped checks local constructor binding.
func TestTSSameNameClassesKeepVariableFieldReadsScoped(t *testing.T) {
	src := []byte(`function first() {
  class Box { value = 1; }
  const b = new Box();
  b.value = 3;
  return b.value;
}
function second() {
  class Box { value = 2; }
  const b = new Box();
  b.value = 4;
  return b.value;
}`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewTypeScriptExtractorWithOptions(options).Extract("scoped-vars.ts", src, nil)
		if err != nil {
			t.Fatal(err)
		}
		fields := map[int]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "value" {
				fields[node.StartLine] = node.ID
			}
		}
		want := map[int]string{5: fields[2], 11: fields[8]}
		writes := map[int]string{4: fields[2], 10: fields[8]}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReads && want[edge.Line] != "" {
				if edge.To != want[edge.Line] {
					t.Fatalf("line %d reads %s, want %s", edge.Line, edge.To, want[edge.Line])
				}
				delete(want, edge.Line)
			}
			if edge.Kind == basetypes.EdgeWrites && writes[edge.Line] != "" {
				if edge.To != writes[edge.Line] {
					t.Fatalf("line %d writes %s, want %s", edge.Line, edge.To, writes[edge.Line])
				}
				delete(writes, edge.Line)
			}
		}
		if len(want) != 0 || len(writes) != 0 {
			t.Fatalf("missing local field accesses: reads=%v writes=%v", want, writes)
		}
	}
}
