package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaInlineConstructorCallReceiver checks explicit type evidence for an inline new receiver.
func TestJavaInlineConstructorCallReceiver(t *testing.T) {
	source := []byte(`class Worker { void run() {} }
class Use { void call() { new Worker().run(); } }`)
	result, err := NewJavaExtractor().Extract("Use.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "run" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != "Worker" {
			t.Fatalf("inline constructor receiver=%v, want Worker", edge.Meta[basetypes.MetaReceiverType])
		}
		return
	}
	t.Fatal("missing inline constructor method call")
}
