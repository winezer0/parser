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

// TestTypeScriptGenericHeritageKeepsTopLevelTargets checks generic commas are not separators.
func TestTypeScriptGenericHeritageKeepsTopLevelTargets(t *testing.T) {
	src := []byte(`interface Pair<A, B> {}
interface Marker {}
interface Derived extends Pair<string, number>, Marker {}
class Impl implements Pair<string, number>, Marker {}`)
	result, err := NewTypeScriptExtractor().Extract("generic-heritage.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		from   string
		kind   basetypes.NodeKind
		target string
	}{
		{"Derived", basetypes.KindInterface, "Pair"},
		{"Derived", basetypes.KindInterface, "Marker"},
		{"Impl", basetypes.KindType, "Pair"},
		{"Impl", basetypes.KindType, "Marker"},
	} {
		var owner string
		for _, node := range result.Nodes {
			if node.Name == tc.from && node.Kind == tc.kind {
				owner = node.ID
			}
		}
		if owner == "" {
			t.Fatalf("missing owner %s", tc.from)
		}
		found := false
		for _, edge := range result.Edges {
			if edge.From != owner || (edge.Kind != basetypes.EdgeExtends && edge.Kind != basetypes.EdgeImplements) {
				continue
			}
			to := basetypes.ToNodeFromID(edge.To)
			if to.Name == tc.target {
				found = true
			}
			if to.Name == "number>" || to.Name == "number" {
				t.Fatalf("generic argument became heritage target: %+v", edge)
			}
		}
		if !found {
			t.Errorf("%s missing heritage target %s", tc.from, tc.target)
		}
	}
}
