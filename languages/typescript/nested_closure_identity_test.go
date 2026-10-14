package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSNestedClosureFactsHaveOneOwner checks nested identity and capture scope.
func TestTSNestedClosureFactsHaveOneOwner(t *testing.T) {
	src := []byte(`function outer(secret: string) {
  const first = () => {
    const second = () => secret;
    return second;
  };
  return first;
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-closures.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures[node.StartLine] = node.ID
		}
	}
	if len(closures) != 2 || closures[2] == "" || closures[3] == "" {
		t.Fatalf("closure identities=%v", closures)
	}
	member, innerCapture, outerCapture := 0, 0, 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == closures[3] && edge.To == closures[2] {
			member++
		}
		if edge.Kind == basetypes.EdgeCaptures && edge.Meta[basetypes.MetaName] == "secret" {
			if edge.From == closures[3] {
				innerCapture++
			}
			if edge.From == closures[2] {
				outerCapture++
			}
		}
	}
	if member != 1 || innerCapture != 1 || outerCapture != 0 {
		t.Fatalf("nested owner=%d inner captures=%d outer captures=%d", member, innerCapture, outerCapture)
	}
}
