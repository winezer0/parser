package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaSameArityLiteralAndBindingTypes selects only exact overload evidence.
func TestJavaSameArityLiteralAndBindingTypes(t *testing.T) {
	source := []byte(`class StringBox { int x; }
class IntBox { int x; }
class LongBox { int x; }
class BoolBox { int x; }
class TokenBox { int x; }
class Token {}
class StringHolder { StringBox box; }
class IntHolder { IntBox box; }
class LongHolder { LongBox box; }
class BoolHolder { BoolBox box; }
class TokenHolder { TokenBox box; }
class Use {
  StringHolder pick(String v) { return new StringHolder(); }
  IntHolder pick(int v) { return new IntHolder(); }
  LongHolder pick(long v) { return new LongHolder(); }
  BoolHolder pick(boolean v) { return new BoolHolder(); }
  TokenHolder pick(Token v) { return new TokenHolder(); }
  void sink(int v) {}
  void run(Token token) {
    sink(pick("text").box.x);
    sink(pick(1).box.x);
    sink(pick(1L).box.x);
    sink(pick(true).box.x);
    sink(pick(new Token()).box.x);
    sink(pick((token)).box.x);
  }
}`)
	result, err := NewJavaExtractor().Extract("argument_types.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			fields[node.TypeName] = node.ID
		}
	}
	want := map[int]string{20: "StringBox", 21: "IntBox", 22: "LongBox", 23: "BoolBox", 24: "TokenBox", 25: "TokenBox"}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads {
			continue
		}
		typeName, ok := want[edge.Line]
		if !ok || basetypes.ToNodeFromID(edge.To).Name != "x" {
			continue
		}
		seen[edge.Line]++
		if fields[typeName] == "" || edge.To != fields[typeName] {
			t.Errorf("line %d field=%q, want %s (%q)", edge.Line, edge.To, typeName, fields[typeName])
		}
	}
	for line, typeName := range want {
		if seen[line] != 1 {
			t.Errorf("line %d reads=%d, want one %s.x", line, seen[line], typeName)
		}
	}
}
