package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaBaseFullCallResultsDoNotDuplicate keeps direct call sites distinct.
func TestJavaBaseFullCallResultsDoNotDuplicate(t *testing.T) {
	const source = `class Use {
 String source() { return "x"; }
 void sink(String value) {}
 void run() {
  String value = source();
  value = source();
  sink(value);
 }
}`
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("call-results.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	returns := map[int]int{}
	for _, edge := range result.Edges {
		from := basetypes.ToNodeFromID(edge.From)
		if edge.Kind == basetypes.EdgeValueFlow && from.Name == "source" && (from.NodeKind == basetypes.KindFunction || from.NodeKind == basetypes.KindMethod) {
			t.Errorf("call result bypasses invocation binding: %+v", edge)
		}
		if edge.Kind != basetypes.EdgeReturnsTo || edge.Meta[basetypes.MetaReturnsToCall] != true {
			continue
		}
		if edge.From == edge.Meta[basetypes.MetaCallerCallable] && edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueCall {
			if edge.Meta[basetypes.MetaCandidate] != true || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate {
				t.Fatalf("opaque obligation lacks candidate evidence: %+v", edge.Meta)
			}
			continue
		}
		if edge.Line == 5 || edge.Line == 6 {
			returns[edge.Line]++
		}
	}
	if returns[5] != 1 || returns[6] != 1 {
		t.Errorf("direct call result edges=%v, want one at each site", returns)
	}
}
