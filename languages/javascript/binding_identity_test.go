package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJSSameLineBindingsRemainDistinct(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("same-line.js", []byte(`function first(e){let x=e;} function second(e){let x=e;}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	assertDistinctJSBindings(t, result, basetypes.KindParam, "e", basetypes.EdgeParamOf)
	assertDistinctJSBindings(t, result, basetypes.KindLocal, "x", basetypes.EdgeMemberOf)
}

func assertDistinctJSBindings(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string, ownershipKind basetypes.EdgeKind) {
	t.Helper()
	bindings := make(map[string]bool)
	owners := make(map[string]map[string]bool)
	for _, node := range result.Nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			bindings[node.ID] = true
		}
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == ownershipKind && bindings[edge.From] {
			if owners[edge.From] == nil {
				owners[edge.From] = make(map[string]bool)
			}
			owners[edge.From][edge.To] = true
		}
	}
	if len(bindings) != 2 || len(owners) != 2 {
		t.Fatalf("bindings=%v owners=%v, want two distinct owned bindings", bindings, owners)
	}
	for bindingID, ownerSet := range owners {
		if len(ownerSet) != 1 {
			t.Fatalf("binding %q owners=%v, want one", bindingID, ownerSet)
		}
	}
}
