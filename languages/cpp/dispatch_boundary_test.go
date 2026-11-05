package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestCppDispatchBoundaries preserves syntax without claiming unresolved language dispatch.
func TestCppDispatchBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, source, callee, state string }{
		{"ADL class argument", `namespace N{struct Item{};int choose(Item);}int choose(int);int run(N::Item value){return choose(value);}`, "choose", basetypes.LexicalUnknown},
		{"function template", `template<class T>T identity(T value){return value;}int run(int value){return identity<int>(value);}`, "identity", basetypes.LexicalUnknown},
		{"function pointer", `int choose(int);int run(int(*choose)(int),int value){return (*choose)(value);}`, "choose", basetypes.LexicalUnknown},
		{"ambiguous inheritance", `struct A{int hit();};struct B{int hit();};struct C:A,B{};int run(C value){return value.hit();}`, "hit", basetypes.LexicalUnknown},
		{"primitive argument", `int choose(int);int run(int value){return choose(value);}`, "choose", basetypes.LexicalBound},
		{"global class ordinary target", `struct Item{};int choose(Item);int run(Item value){return choose(value);}`, "choose", basetypes.LexicalBound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewCppExtractor().Extract("boundary.cpp", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.From != findCppFuncNodeID(result, "run") {
					continue
				}
				found = true
				if edge.Meta[basetypes.MetaLexicalState] != tc.state {
					t.Fatalf("state=%v want=%s", edge.Meta[basetypes.MetaLexicalState], tc.state)
				}
				if tc.name == "global class ordinary target" && (edge.Meta[basetypes.MetaCandidate] != true || edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate) {
					t.Fatalf("ordinary ADL target must retain candidate proof: %v", edge.Meta)
				}
			}
			if !found {
				t.Fatalf("missing call %s", tc.callee)
			}
		})
	}
}
