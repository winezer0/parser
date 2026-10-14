package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppQtSignalsRespectOccurrenceOwner rejects comments and line-only owners.
func TestCppQtSignalsRespectOccurrenceOwner(t *testing.T) {
	src := []byte(`class Device { Q_OBJECT }; void first() { emit ready(); } void second() { emit changed(); } // emit ghost();`)
	result, err := NewCppExtractor().Extract("Device.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.ID] = node.Name
		}
	}
	facts := map[string]int{}
	cols := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits || len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaQtSignal {
			continue
		}
		name, _ := edge.Meta[basetypes.MetaSignalName].(string)
		facts[owners[edge.From]+":"+name]++
		cols[edge.SourceCol] = true
	}
	if facts["first:ready"] != 1 || facts["second:changed"] != 1 || len(facts) != 2 || len(cols) != 2 || cols[0] {
		t.Fatalf("facts=%v columns=%v", facts, cols)
	}
}
