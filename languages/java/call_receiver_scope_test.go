package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaCallReceiverUsesLexicalType checks sibling methods with the same local name.
func TestJavaCallReceiverUsesLexicalType(t *testing.T) {
	source := []byte(`class Alpha { void ping() {} }
class Beta { void ping() {} }
class Use {
 void first() { Alpha worker = new Alpha(); worker.ping(); }
 void second() { Beta worker = new Beta(); worker.ping(); }
}`)
	result, err := NewJavaExtractor().Extract("Use.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{4: "Alpha", 5: "Beta"}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "ping" {
			continue
		}
		if expected, ok := want[edge.Line]; ok {
			if edge.Meta[basetypes.MetaReceiverType] != expected {
				t.Errorf("line %d receiver=%v, want %s", edge.Line, edge.Meta[basetypes.MetaReceiverType], expected)
			}
			delete(want, edge.Line)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing calls %v", want)
	}
}

// TestJavaUnknownShadowDoesNotBorrowFieldType checks incomplete local evidence.
func TestJavaUnknownShadowDoesNotBorrowFieldType(t *testing.T) {
	source := []byte(`class Worker { void ping() {} }
class Use {
 Worker worker;
 Object choose() { return null; }
 void run() {
  var worker = choose();
  worker.ping();
 }
}`)
	result, err := NewJavaExtractor().Extract("Use.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 7 || basetypes.ToNodeFromID(edge.To).Name != "ping" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != nil {
			t.Fatalf("unknown local receiver was assigned type %v", edge.Meta[basetypes.MetaReceiverType])
		}
		return
	}
	t.Fatal("missing shadowed call")
}

// TestJavaSameNameDeclarationsKeepDistinctNodes checks class and overload identity.
func TestJavaSameNameDeclarationsKeepDistinctNodes(t *testing.T) {
	source := []byte(`class Alpha { void ping() {} }
class Beta { void ping() {} }
class Box {
 Box() {}
 Box(String value) {}
 void run(int value) {}
 void run(String value) {}
}`)
	result, err := NewJavaExtractor().Extract("Names.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{1: "Alpha.ping", 2: "Beta.ping", 4: "Box.Box", 5: "Box.Box", 6: "Box.run", 7: "Box.run"}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindMethod {
			continue
		}
		if expected, ok := want[node.StartLine]; ok {
			if node.TypeName+"."+node.Name != expected {
				t.Errorf("line %d method=%s.%s, want %s", node.StartLine, node.TypeName, node.Name, expected)
			}
			delete(want, node.StartLine)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing declarations at lines %v", want)
	}
}
