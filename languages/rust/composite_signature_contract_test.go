package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustCompositeSignatureKeepsComponentTypes checks callable type evidence.
func TestRustCompositeSignatureKeepsComponentTypes(t *testing.T) {
	const source = `trait Service {}
fn inspect(callback: fn(i32) -> bool, values: [i32; 2], service: &dyn Service) -> [i32; 2] { values }`
	result, err := NewRustExtractor().Extract("composite.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, params := "", map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "inspect" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam {
			params[node.Name] = node.ID
		}
	}
	if owner == "" || params["callback"] == "" || params["values"] == "" || params["service"] == "" {
		t.Fatalf("owner=%q params=%v", owner, params)
	}
	refs := map[string]map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReferences || edge.Meta[basetypes.MetaRefContext] != basetypes.RefContextType {
			continue
		}
		if refs[edge.From] == nil {
			refs[edge.From] = map[string]bool{}
		}
		refs[edge.From][result.EdgeTargetIdentity(edge).Name] = true
	}
	for _, item := range []struct{ id, component string }{{params["callback"], "i32"}, {params["callback"], "bool"}, {params["values"], "i32"}, {owner, "i32"}} {
		if !refs[item.id][item.component] {
			t.Errorf("missing %s component on %q: %v", item.component, item.id, refs[item.id])
		}
	}
}
