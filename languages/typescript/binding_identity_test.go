package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptSameLineBindingsRemainDistinct(t *testing.T) {
	result, err := NewTypeScriptExtractor().Extract("same-line.ts", []byte(`function first(e: string){let x=e;} function second(e: string){let x=e;}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		kind     basetypes.NodeKind
		name     string
		edgeKind basetypes.EdgeKind
	}{
		{kind: basetypes.KindParam, name: "e", edgeKind: basetypes.EdgeParamOf},
		{kind: basetypes.KindLocal, name: "x", edgeKind: basetypes.EdgeMemberOf},
	} {
		bindings := make(map[string]bool)
		owners := make(map[string]map[string]bool)
		for _, node := range result.Nodes {
			if node != nil && node.Kind == test.kind && node.Name == test.name {
				bindings[node.ID] = true
			}
		}
		for _, edge := range result.Edges {
			if edge != nil && edge.Kind == test.edgeKind && bindings[edge.From] {
				if owners[edge.From] == nil {
					owners[edge.From] = make(map[string]bool)
				}
				owners[edge.From][edge.To] = true
			}
		}
		if len(bindings) != 2 || len(owners) != 2 {
			t.Fatalf("%s bindings=%v owners=%v, want two distinct owned bindings", test.name, bindings, owners)
		}
		for bindingID, ownerSet := range owners {
			if len(ownerSet) != 1 {
				t.Fatalf("binding %q owners=%v, want one", bindingID, ownerSet)
			}
		}
	}
}
