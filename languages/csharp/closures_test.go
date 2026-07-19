package csharp

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpClosureNode verifies that lambda expressions produce canonical closure nodes.
func TestCSharpClosureNode(t *testing.T) {
	src := []byte(`class Test {
    int Outer() {
        Func<int, int> fn = x => x + 42;
        return fn(0);
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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
	if !strings.HasPrefix(closureNode.ID, "NODE::") && !strings.HasPrefix(closureNode.ID, "UNRS::") {
		t.Fatalf("closure ID should be canonical (NODE:: or UNRS:: prefix), got %s", closureNode.ID)
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node, got %+v", closureNode.Meta)
	}
}

// TestCSharpClosureMemberOf verifies that EdgeMemberOf points from closure to owner.
func TestCSharpClosureMemberOf(t *testing.T) {
	src := []byte(`class Runner {
    int Run() {
        Func<int> fn = () => 1;
        return fn();
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("Runner.cs", src, nil)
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
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(e.To, "Run") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to Run method")
	}
}

// TestCSharpClosureMultipleLambdas verifies multiple lambdas under one owner.
func TestCSharpClosureMultipleLambdas(t *testing.T) {
	src := []byte(`class Calc {
    void Ops() {
        Func<int> a = () => 1;
        Func<int> b = () => 2;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("Calc.cs", src, nil)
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

// TestCSharpClosureCanonicalID verifies that closure IDs are canonical.
func TestCSharpClosureCanonicalID(t *testing.T) {
	src := []byte(`class Demo {
    int Run(int x) {
        Func<int, int> fn = y => x + y;
        return fn(1);
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("Demo.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			if !strings.HasPrefix(n.ID, "NODE::") && !strings.HasPrefix(n.ID, "UNRS::") {
				t.Fatalf("closure ID should be canonical, got %s", n.ID)
			}
			// Verify the ID does NOT contain the old legacy suffix
			if strings.Contains(n.ID, "#closure@+") {
				t.Fatalf("closure ID should not contain legacy #closure@+ suffix, got %s", n.ID)
			}
			return
		}
	}
	t.Fatal("expected KindClosure node")
}
