package basetypes

import "testing"

// TestCanonicalEndpointKeepsExactOccurrence preserves distinct nested values sharing a starting token.
func TestCanonicalEndpointKeepsExactOccurrence(t *testing.T) {
	first := &Node{Kind: KindLocal, Name: "$call_result", FilePath: "nested.go", StartLine: 1, StartCol: 10, QualName: "owner.result.first"}
	second := &Node{Kind: KindLocal, Name: "$call_result", FilePath: "nested.go", StartLine: 1, StartCol: 10, QualName: "owner.result.second"}
	first.InitNodeID()
	second.InitNodeID()
	result := &ExtractionResult{Nodes: []*Node{first, second}, Edges: []*Edge{{From: first.ID, To: second.ID, Kind: EdgeValueFlow}}}
	CanonicalizeKnownNodeEndpoints(result)
	if result.Edges[0].From != first.ID || result.Edges[0].To != second.ID {
		t.Fatal("distinct actual values were collapsed by their shared position")
	}
}
