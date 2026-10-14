package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustTupleSignatureKeepsComponentTypes checks tuple parameter and return evidence.
func TestRustTupleSignatureKeepsComponentTypes(t *testing.T) {
	const source = `fn echo(pair: (i32, String)) -> (i32, String) { pair }`
	result, err := NewRustExtractor().Extract("tuple.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, param := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "echo" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "pair" {
			param = node.ID
		}
	}
	if owner == "" || param == "" {
		t.Fatalf("missing owner=%q param=%q", owner, param)
	}
	refs := map[string]map[string]bool{owner: {}, param: {}}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReferences || edge.Meta[basetypes.MetaRefContext] != basetypes.RefContextType || refs[edge.From] == nil {
			continue
		}
		refs[edge.From][basetypes.ToNodeFromID(edge.To).Name] = true
	}
	for _, id := range []string{owner, param} {
		if !refs[id]["i32"] || !refs[id]["String"] {
			t.Fatalf("tuple references for %s = %v", id, refs[id])
		}
	}
}
