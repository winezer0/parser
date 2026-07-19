package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptInterfaceHeritageExtendsResolvedSibling(t *testing.T) {
	src := []byte(`interface Base {
  id: string;
}

interface Derived extends Base {
  name: string;
}
`)
	result, err := NewTypeScriptExtractor().Extract("types.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	baseID := findInterfaceNodeID(result, "Base")
	derivedID := findInterfaceNodeID(result, "Derived")
	if baseID == "" || derivedID == "" {
		t.Fatalf("expected Base and Derived interface nodes, got base=%q derived=%q", baseID, derivedID)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeExtends || edge.From != derivedID || edge.To != baseID {
			continue
		}
		if edge.Origin != "" && edge.Origin != basetypes.OriginASTResolved {
			t.Fatalf("unexpected extends origin: %q", edge.Origin)
		}
		return
	}
	t.Fatalf("expected Derived extends Base edge, got %#v", result.Edges)
}

func findInterfaceNodeID(result *basetypes.ExtractionResult, name string) string {
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindInterface && node.Name == name {
			return node.ID
		}
	}
	return ""
}
