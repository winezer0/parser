package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSPlainDecoratorsAnnotateTheirOwners checks decorators without calls.
func TestTSPlainDecoratorsAnnotateTheirOwners(t *testing.T) {
	src := []byte(`@sealed
class Box {
  @logged
  run() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("decorators.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Box" || node.Kind == basetypes.KindMethod && node.Name == "run" {
			owners[node.Name] = node.ID
		}
	}
	want := map[string]string{owners["Box"]: "sealed", owners["run"]: "logged"}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeAnnotated {
			continue
		}
		if expected, ok := want[edge.From]; ok && basetypes.ToNodeFromID(edge.To).Name == expected {
			delete(want, edge.From)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing plain decorator edges: %v", want)
	}
}
