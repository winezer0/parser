package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustBindingEdgeCasesAvoidSyntheticIgnoredLocals verifies declaration and assignment boundaries.
func TestRustBindingEdgeCasesAvoidSyntheticIgnoredLocals(t *testing.T) {
	const source = `fn run(input: i32) {
    let _ = input;
    let declared: i32;
    let (left, right) = (input, input);
    let copy = input;
    output = copy;
    _ = output;
}
`
	result, err := NewRustExtractor().Extract("bindings.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[string]string{}
	paramID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal {
			locals[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			paramID = node.ID
		}
	}
	if paramID == "" || locals["copy"] == "" || locals["output"] == "" {
		t.Fatalf("param=%q locals=%v", paramID, locals)
	}
	if locals["_"] != "" || locals["declared"] != "" || locals["left"] != "" || locals["right"] != "" {
		t.Fatalf("unexpected locals=%v", locals)
	}
	flows := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow {
			flows[edge.From+":"+edge.To] = true
		}
	}
	if !flows[paramID+":"+locals["copy"]] || !flows[locals["copy"]+":"+locals["output"]] {
		t.Fatalf("flows=%v", flows)
	}
}
