package cpp

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCppClosureNode(t *testing.T) {
	src := []byte(`int outer() {
    auto fn = []() { return 42; };
    return 0;
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src)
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
	if !strings.Contains(string(closureNode.ID), "#closure@+") {
		t.Fatalf("closure ID should contain #closure@+, got %s", string(closureNode.ID))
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
	result, err := extractor.Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}

	var closureID basetypes.NodeString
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
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(string(e.To), "runner") {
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
	result, err := extractor.Extract("test.cpp", src)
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
