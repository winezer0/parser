package java

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJavaClosureNode(t *testing.T) {
	src := []byte(`class Test {
    int outer() {
        java.util.function.Supplier<Integer> fn = () -> 42;
        return 0;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("Test.java", src, nil)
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
		t.Fatalf("expected is_closure meta on closure node")
	}
}

func TestJavaClosureMemberOf(t *testing.T) {
	src := []byte(`class Runner {
    int run() {
        java.util.function.Supplier<Integer> fn = () -> 1;
        return fn.get();
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("Runner.java", src, nil)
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
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(e.To, "run") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to run")
	}
}

func TestJavaClosureMultipleLambdas(t *testing.T) {
	src := []byte(`class Calc {
    void ops() {
        java.util.function.IntSupplier a = () -> 1;
        java.util.function.IntSupplier b = () -> 2;
    }
}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("Calc.java", src, nil)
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
