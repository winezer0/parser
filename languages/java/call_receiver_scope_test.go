package java

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaDeclaredReceiverSurvivesValueWrites separates a declared type from mutable value certainty.
func TestJavaDeclaredReceiverSurvivesValueWrites(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"direct assignment", `String value = input; value = input; value.length();`, "String"},
		{"loop assignment", `String value = input; while (again) { value = input; value.length(); }`, "String"},
		{"branch assignment", `String value = input; if (again) { value = input; } value.length();`, "String"},
		{"field assignment", `value = input; if (again) { value = input; } value.length();`, "String"},
		{"parameter assignment", `if (again) { input = ""; } input.length();`, "String"},
		{"unknown var shadow", `var value = choose(); value = choose(); value.length();`, ""},
		{"untyped lambda shadow", `java.util.function.ToIntFunction<String> fn = value -> value.length();`, ""},
		{"typed lambda", `java.util.function.ToIntFunction<String> fn = (String value) -> value.length();`, "String"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf("class Service { String value; Object choose() { return null; } void inspect(String input, boolean again) { %s } }", tc.body))
			result, err := NewJavaExtractor().Extract("Service.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "length" {
					continue
				}
				found = true
				typed, _ := edge.Meta[basetypes.MetaReceiverType].(string)
				if typed != tc.want {
					t.Fatalf("receiver type = %q, want %q", typed, tc.want)
				}
				if (tc.name == "loop assignment" || tc.name == "branch assignment") && edge.Meta[basetypes.MetaLexicalState] != basetypes.LexicalUnknown {
					t.Fatalf("mutable value certainty was changed: %v", edge.Meta[basetypes.MetaLexicalState])
				}
			}
			if !found {
				t.Fatal("missing length call")
			}
		})
	}
}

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
