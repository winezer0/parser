package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSOptionalAndRestSignaturePreservesPositions checks parameter graph facts.
func TestTSOptionalAndRestSignaturePreservesPositions(t *testing.T) {
	src := []byte("function collect(first: string, second?: number, ...rest: string[]): void {}")
	result, err := NewTypeScriptExtractor().Extract("signature.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var owner *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "collect" {
			owner = node
		}
	}
	if owner == nil || owner.ArgCount == nil || owner.ArgCount.Contains(0) || !owner.ArgCount.Contains(1) || !owner.ArgCount.Contains(3) {
		t.Fatalf("collect arity=%#v", owner)
	}
	want := map[string]int{"first": 1, "second": 2, "rest": 3}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindParam {
			continue
		}
		if position, ok := want[node.Name]; ok {
			if node.Meta[basetypes.MetaPosition] != position {
				t.Errorf("%s position=%v, want %d", node.Name, node.Meta[basetypes.MetaPosition], position)
			}
			if node.Name == "rest" && node.Meta[basetypes.MetaVariadic] != true {
				t.Error("rest parameter lacks variadic evidence")
			}
			delete(want, node.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing parameter nodes: %v", want)
	}
}
