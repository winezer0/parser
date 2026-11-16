package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestJavaReturnBindingOrigin preserves candidate uncertainty in exact result assignments.
func TestJavaReturnBindingOrigin(t *testing.T) {
	for _, candidate := range []bool{false, true} {
		result := &basetypes.ExtractionResult{}
		em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "Flow.java", Language: basetypes.LanguageJava, Result: result})
		callee := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "read", Language: basetypes.LanguageJava, IsResolved: true}
		target := basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "value", Language: basetypes.LanguageJava, IsResolved: true}
		fact := basetypes.CallFact{Caller: "owner", Callee: callee.ToNodeID(), CallLine: 4, CallCol: 8,
			ResultFacts: []basetypes.CallResultFact{{Target: target.ToNodeID(), Position: 0, Meta: map[string]any{basetypes.MetaCandidate: candidate}}}}
		materializeJavaCallFact(fact, em)
		want := basetypes.OriginASTResolved
		if candidate {
			want = basetypes.OriginASTInferred
		}
		edge := result.Edges[0]
		if edge.Origin != want || edge.From != callee.ToNodeID() || edge.To != target.ToNodeID() || edge.Meta[basetypes.MetaReturnPosition] != 0 {
			t.Fatalf("return binding = %+v, want origin %s and exact slot 0", edge, want)
		}
	}
}
