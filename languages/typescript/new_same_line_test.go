package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTSNewCallsKeepSameLineColumns(t *testing.T) {
	const source = "class Box {}\nexport function makeBoxes() { new Box(); new Box(); }\n"
	result, err := NewTypeScriptExtractor().Extract("construct.ts", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]bool{31: false, 42: false}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaIsConstructor] != true || edge.Line != 2 {
			continue
		}
		if _, ok := want[edge.SourceCol]; !ok {
			t.Errorf("constructor source column=%d, want 31 or 42: %+v", edge.SourceCol, edge)
			continue
		}
		want[edge.SourceCol] = true
	}
	for col, found := range want {
		if !found {
			t.Errorf("missing constructor call at column %d", col)
		}
	}
}
