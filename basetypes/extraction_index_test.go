package basetypes

import "testing"

func TestExtractionResultNodeByIDIndexesAllNodeKindsWithoutChangingDeduplication(t *testing.T) {
	result := &ExtractionResult{}
	first := &Node{ID: "function", Kind: KindFunction, Name: "first"}
	second := &Node{ID: "function", Kind: KindFunction, Name: "second"}
	result.AddNode(first)
	result.AddNode(second)

	if got := result.NodeByID(first.ID); got != first {
		t.Fatalf("NodeByID() = %#v, want first node", got)
	}
	if len(result.Nodes) != 2 {
		t.Fatalf("non-value node deduplication changed: %#v", result.Nodes)
	}
}
