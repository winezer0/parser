package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustGenericImplMethodResolvesNormalizedReceiver verifies generic impl methods resolve from instantiated values.
func TestRustGenericImplMethodResolvesNormalizedReceiver(t *testing.T) {
	const source = `struct Boxed<T> { value: T }
impl<T> Boxed<T> { fn get(&self) -> &T { &self.value } }
fn run(boxed: Boxed<i32>) { boxed.get(); }
`
	result, err := NewRustExtractor().Extract("generic_impl.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	runID, methodID := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			runID = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "get" {
			methodID = node.ID
		}
	}
	if runID == "" || methodID == "" {
		t.Fatalf("run=%q method=%q", runID, methodID)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == runID && edge.To == methodID && edge.Meta[basetypes.MetaReceiverType] == "Boxed" {
			return
		}
	}
	t.Fatal("missing resolved generic impl call")
}
