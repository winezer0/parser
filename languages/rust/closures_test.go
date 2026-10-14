package rust

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
)

func TestRustClosureNodeUsesCanonicalID(t *testing.T) {
	src := []byte(`fn runner() {
    let add = |x: i32| x + 1;
    let _ = add(1);
}
`)

	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node for closure expression")
	}
	if strings.Contains(closureNode.ID, "#closure@+") {
		t.Fatalf("closure ID should use canonical ToNode format, got %s", closureNode.ID)
	}
	if !strings.HasPrefix(closureNode.ID, basetypes.ResolvedNodePrefix) {
		t.Fatalf("closure ID should use canonical resolved prefix, got %s", closureNode.ID)
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
	if closureNode.Name != langnaming.MakeClosureName(2) {
		t.Fatalf("unexpected closure name, got %s", closureNode.Name)
	}

	expectedNode := &basetypes.Node{
		Kind:      basetypes.KindClosure,
		Name:      langnaming.MakeClosureName(2),
		FilePath:  "test.rs",
		StartLine: 2,
		Language:  basetypes.LanguageRust,
		StartCol:  15,
	}
	expectedID := expectedNode.InitNodeID()
	if closureNode.ID != expectedID {
		t.Fatalf("unexpected closure ID, got %s want %s", closureNode.ID, expectedID)
	}
}

func TestRustClosureMemberOfUsesCanonicalID(t *testing.T) {
	src := []byte(`fn runner() {
    let add = |x: i32| x + 1;
    let _ = add(1);
}
`)

	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(e.To, "runner") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to runner")
	}
}
