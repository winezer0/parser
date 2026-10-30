package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonCallReceiverMode preserves the descriptor invocation convention before resolution.
func TestPythonCallReceiverMode(t *testing.T) {
	const source = "class Service:\n    def method(self, value): pass\ndef run(service: Service, value):\n    Service.method(service, value)\n    service.method(value)\n"
	result, err := NewPythonExtractor().Extract("receiver.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "method" {
			got[edge.Line], _ = edge.Meta[basetypes.MetaCallReceiverMode].(string)
		}
	}
	for line, want := range map[int]string{4: basetypes.CallReceiverExplicit, 5: basetypes.CallReceiverBound} {
		if got[line] != want {
			t.Errorf("line %d receiver convention=%q want=%q", line, got[line], want)
		}
	}
}
