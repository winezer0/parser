package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPyClosureLambdaNode(t *testing.T) {
	src := []byte(`def outer():
    fn = lambda x: x + 1
    return fn(5)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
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

func TestPyClosureInnerFuncNode(t *testing.T) {
	src := []byte(`def outer():
    def inner():
        return 42
    return inner()
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	var closureCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureCount++
		}
	}
	if closureCount < 1 {
		t.Fatal("expected at least 1 KindClosure node for inner function")
	}
}

func TestPyClosureMemberOf(t *testing.T) {
	src := []byte(`def runner():
    fn = lambda: 1
    return fn()
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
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

func TestPyClosureMultipleLambdas(t *testing.T) {
	src := []byte(`def outer():
    a = lambda: 1
    b = lambda: 2
    return a() + b()
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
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
