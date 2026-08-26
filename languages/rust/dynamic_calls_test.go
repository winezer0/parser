package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestRustSymbolLookupCallEmitsDynamicFact(t *testing.T) {
	result, err := NewRustExtractor().Extract("lookup.rs", []byte(`fn invoke(lib: &Library) {
    let symbol = lib.get::<unsafe extern "C" fn()>(b"run").unwrap();
    symbol.call();
}
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismSymbolLookup) {
			if basetypes.DynamicCallFactFromEdge(edge).Key != "run" {
				t.Fatalf("dynamic fact = %#v", basetypes.DynamicCallFactFromEdge(edge))
			}
			return
		}
	}
	t.Fatal("missing Rust symbol lookup edge")
}
