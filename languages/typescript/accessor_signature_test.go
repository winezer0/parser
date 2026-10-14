package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSAccessorsKeepDistinctSignatures checks getter and setter graph facts.
func TestTSAccessorsKeepDistinctSignatures(t *testing.T) {
	src := []byte(`class Box {
  get value(): string { return 'x'; }
  set value(next: string) { this.stored = next; }
  stored = '';
}`)
	result, err := NewTypeScriptExtractor().Extract("accessor.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "value" {
			methods[node.StartLine] = node.ID
		}
	}
	if len(methods) != 2 || methods[2] == "" || methods[3] == "" || methods[2] == methods[3] {
		t.Fatalf("getter/setter method identities=%v", methods)
	}
	getterReturn, setterParam := false, false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturns && edge.From == methods[2] && basetypes.ToNodeFromID(edge.To).Name == "string" {
			getterReturn = true
		}
		if edge.Kind == basetypes.EdgeParamOf && edge.To == methods[3] && basetypes.ToNodeFromID(edge.From).Name == "next" {
			setterParam = true
		}
	}
	if !getterReturn || !setterParam {
		t.Fatalf("accessor signature edges: return=%v param=%v", getterReturn, setterParam)
	}
}
