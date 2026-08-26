package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCppSymbolLookupCallEmitsDynamicFact(t *testing.T) {
	result, err := NewCppExtractor().Extract("lookup.cpp", []byte(`void load(void *handle) { dlsym(handle, "run"); }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismSymbolLookup) {
			return
		}
	}
	t.Fatal("missing C++ symbol lookup edge")
}
