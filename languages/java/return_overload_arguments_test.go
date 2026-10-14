package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaReturnOverloadExactArgumentForms checks typed receiver evidence across argument forms.
func TestJavaReturnOverloadExactArgumentForms(t *testing.T) {
	const source = `class BoolBox { int x; }
class LongBox { int x; }
class ObjectBox { int x; }
class Input {}
class Factory {
 BoolBox choose(boolean value) { return new BoolBox(); }
 LongBox choose(long value) { return new LongBox(); }
 ObjectBox choose(Input value) { return new ObjectBox(); }
}
class Use {
 int run(Factory factory, Input input) {
  int a = factory.choose(true).x;
  int b = factory.choose(1L).x;
  int c = factory.choose(new Input()).x;
  int d = factory.choose(input).x;
  return a + b + c + d;
 }
}`
	result, err := NewJavaExtractor().Extract("overload-forms.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			fields[node.TypeName] = node.ID
		}
	}
	want := map[int]string{12: fields["BoolBox"], 13: fields["LongBox"], 14: fields["ObjectBox"], 15: fields["ObjectBox"]}
	for line, fieldID := range want {
		if fieldID == "" {
			t.Fatalf("missing field declaration at line %d", line)
		}
	}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || basetypes.ToNodeFromID(edge.To).Name != "x" {
			continue
		}
		if expected, ok := want[edge.Line]; ok {
			seen[edge.Line]++
			if edge.To != expected {
				t.Errorf("line %d field=%q, want %q", edge.Line, edge.To, expected)
			}
		}
	}
	for line := range want {
		if seen[line] != 1 {
			t.Errorf("line %d reads=%d, want one", line, seen[line])
		}
	}
}

// TestJavaUnknownOverloadArgumentDoesNotGuessReturnType rejects ambiguous local returns.
func TestJavaUnknownOverloadArgumentDoesNotGuessReturnType(t *testing.T) {
	const source = `class A { int x; }
class B { int x; }
class Factory {
 A choose(String value) { return new A(); }
 B choose(int value) { return new B(); }
}
class Use {
 int run(Factory factory, Object value) { return factory.choose(value).x; }
}`
	result, err := NewJavaExtractor().Extract("unknown-overload.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Line == 8 && basetypes.ToNodeFromID(edge.To).Name == "x" && !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("ambiguous overload borrowed a field declaration: %#v", edge)
		}
	}
}
