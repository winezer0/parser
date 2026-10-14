package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonPubSubUsesCallSiteLineAndTransport checks repeated calls and mixed clients.
func TestPythonPubSubUsesCallSiteLineAndTransport(t *testing.T) {
	const source = "def first():\n    redis.publish('shared')\ndef second():\n    redis.publish('shared')\ndef third():\n    kafka.publish('events')\n"
	result, err := NewPythonExtractor().Extract("pubsub_owners.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.StartLine+1] = node.ID
		}
	}
	wantTransport := map[int]string{2: "redis", 4: "redis", 6: "kafka"}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		want, ok := wantTransport[edge.Line]
		if !ok {
			t.Errorf("unexpected publish line %d", edge.Line)
			continue
		}
		if edge.From != owners[edge.Line] || edge.Meta[basetypes.MetaTransport] != want {
			t.Errorf("line %d owner=%s transport=%v, want %s/%s", edge.Line, edge.From, edge.Meta[basetypes.MetaTransport], owners[edge.Line], want)
		}
		seen[edge.Line]++
	}
	for line := range wantTransport {
		if seen[line] != 1 {
			t.Errorf("line %d edges=%d, want 1", line, seen[line])
		}
	}
}
