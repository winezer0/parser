package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSCallReceiverCatchAndBlockShadows preserves outer type only where visible.
func TestTSCallReceiverCatchAndBlockShadows(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
function use() {
  const item: Alpha = new Alpha();
  try { throw item; } catch (item) { item.run(); }
  { const item = { run() {} }; item.run(); }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-calls.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{4: "", 5: "", 6: "Alpha"}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaReceiver] != "item" {
			continue
		}
		if expected, ok := want[edge.Line]; ok {
			if edge.Meta[basetypes.MetaReceiverType] != expected && !(expected == "" && edge.Meta[basetypes.MetaReceiverType] == nil) {
				t.Errorf("line %d receiver type = %v, want %q", edge.Line, edge.Meta[basetypes.MetaReceiverType], expected)
			}
			delete(want, edge.Line)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing calls: %v", want)
	}
}
