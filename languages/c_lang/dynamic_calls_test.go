package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSymbolLookupCallEmitsDynamicFact(t *testing.T) {
	result, err := NewCExtractor().Extract("lookup.c", []byte(`void load(void *handle) { dlsym(handle, "run"); }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismSymbolLookup) {
			return
		}
	}
	t.Fatal("missing C symbol lookup edge")
}
