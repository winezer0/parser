package python

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonBuiltinReceiverFacts keeps annotations without deciding external call identity.
func TestPythonBuiltinReceiverFacts(t *testing.T) {
	for _, annotation := range []string{"str", "bytes", "list[str]", "dict[str, str]", "vendor.str"} {
		t.Run(annotation, func(t *testing.T) {
			extractor := NewPythonExtractor()
			defer extractor.Close()
			result, err := extractor.Extract("receiver.py", []byte(fmt.Sprintf("def inspect(value: %s):\n    return value.strip()\n", annotation)), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				if edge.Meta[basetypes.MetaReceiverType] != normalizePyTypeName(annotation) {
					t.Fatalf("receiver fact lost: %+v", edge)
				}
				return
			}
			t.Fatal("missing call")
		})
	}
}
