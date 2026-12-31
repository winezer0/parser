package cpp

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
)

func TestCppClosureNode(t *testing.T) {
	src := []byte(`int outer() {
    auto fn = []() { return 42; };
    return 0;
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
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
		t.Fatal("expected KindClosure node for lambda expression")
	}
	expectedID := (&basetypes.Node{
		Kind:      basetypes.KindClosure,
		Name:      langnaming.MakeClosureName(2),
		FilePath:  "test.cpp",
		StartLine: 2,
		StartCol:  15,
		EndLine:   2,
		Language:  basetypes.LanguageCpp,
		Meta:      map[string]any{basetypes.MetaIsClosure: true},
	}).InitNodeID()
	if closureNode.ID != expectedID {
		t.Fatalf("closure ID mismatch, got %s want %s", closureNode.ID, expectedID)
	}
	if strings.Contains(closureNode.Name, "#closure@+") {
		t.Fatalf("closure ID should use canonical format, got %s", closureNode.ID)
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
}

func TestCppClosureMemberOf(t *testing.T) {
	src := []byte(`int runner() {
    auto fn = []() { return 1; };
    return fn();
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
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
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && result.EdgeTargetIdentity(e).Name == "runner" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to runner")
	}
}

func TestCppClosureMultipleLambdas(t *testing.T) {
	src := []byte(`int outer() {
    auto a = []() { return 1; };
    auto b = []() { return 2; };
    return a() + b();
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 closure nodes, got %d", count)
	}
}
