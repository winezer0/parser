package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSClassHeritageConnectsExtendsAndImplements checks both relation kinds.
func TestTSClassHeritageConnectsExtendsAndImplements(t *testing.T) {
	src := []byte("class Base {}\ninterface Contract {}\nclass Child extends Base implements Contract {}")
	result, err := NewTypeScriptExtractor().Extract("heritage.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface {
			ids[node.Name] = node.ID
		}
	}
	want := map[basetypes.EdgeKind]string{basetypes.EdgeExtends: ids["Base"], basetypes.EdgeImplements: ids["Contract"]}
	for _, edge := range result.Edges {
		if edge.From == ids["Child"] && edge.To == want[edge.Kind] {
			delete(want, edge.Kind)
		}
	}
	if ids["Child"] == "" || ids["Base"] == "" || ids["Contract"] == "" || len(want) != 0 {
		t.Fatalf("nodes=%v missing relations=%v", ids, want)
	}
}

// TestTSMultipleHeritageTargetsPreserveKinds checks comma separated interface targets.
func TestTSMultipleHeritageTargetsPreserveKinds(t *testing.T) {
	src := []byte("interface First {}\ninterface Second {}\ninterface Combined extends First, Second {}\nclass Base {}\nclass Child extends Base implements First, Second {}")
	result, err := NewTypeScriptExtractor().Extract("multiple-heritage.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface {
			ids[node.Name] = node.ID
		}
	}
	want := map[string]bool{
		ids["Combined"] + ":" + string(basetypes.EdgeExtends) + ":" + ids["First"]:  true,
		ids["Combined"] + ":" + string(basetypes.EdgeExtends) + ":" + ids["Second"]: true,
		ids["Child"] + ":" + string(basetypes.EdgeExtends) + ":" + ids["Base"]:      true,
		ids["Child"] + ":" + string(basetypes.EdgeImplements) + ":" + ids["First"]:  true,
		ids["Child"] + ":" + string(basetypes.EdgeImplements) + ":" + ids["Second"]: true,
	}
	for _, edge := range result.Edges {
		delete(want, edge.From+":"+string(edge.Kind)+":"+edge.To)
	}
	if len(want) != 0 {
		t.Fatalf("missing heritage relations: %v", want)
	}
}

// TestTSInterfaceCommentDoesNotCreateHeritage rejects textual keyword matches.
func TestTSInterfaceCommentDoesNotCreateHeritage(t *testing.T) {
	src := []byte("interface Fake {}\ninterface Child /* extends Fake */ {}")
	result, err := NewTypeScriptExtractor().Extract("comment-heritage.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeExtends {
			continue
		}
		if basetypes.ToNodeFromID(edge.From).Name == "Child" {
			t.Fatalf("comment produced an extends edge: %#v", edge)
		}
	}
}
