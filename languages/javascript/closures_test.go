package javascript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJSClosureNode(t *testing.T) {
	src := []byte(`function outer() {
    const fn = () => 42;
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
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
		t.Fatal("expected KindClosure node for arrow function")
	}
	if !strings.Contains(string(closureNode.ID), "#closure@+") {
		t.Fatalf("closure ID should contain #closure@+, got %s", string(closureNode.ID))
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
}

func TestJSClosureMemberOf(t *testing.T) {
	src := []byte(`function runner() {
    const fn = () => 1;
    return fn();
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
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

func TestJSClosureMultipleArrows(t *testing.T) {
	src := []byte(`function outer() {
    const a = () => 1;
    const b = () => 2;
    return a() + b();
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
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
