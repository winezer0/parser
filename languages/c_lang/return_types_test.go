package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCFunctionReturnPreservesPointerDepth checks base targets and raw pointer depth.
func TestCFunctionReturnPreservesPointerDepth(t *testing.T) {
	tests := []struct {
		name, source, declared, base string
		depth                        int
	}{
		{name: "plain", source: "int plain(void) { return 0; }", declared: "int", base: "int", depth: 0},
		{name: "pointer", source: "int *pointer(void) { return 0; }", declared: "int *", base: "int", depth: 1},
		{name: "double_pointer", source: "int **double_pointer(void) { return 0; }", declared: "int **", base: "int", depth: 2},
		{name: "qualified_pointer", source: "const char *qualified_pointer(void) { return 0; }", declared: "const char *", base: "char", depth: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewCExtractor().Extract("return.c", []byte(tt.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeReturns {
					continue
				}
				if from := basetypes.ToNodeFromID(edge.From); from.Name != tt.name {
					continue
				}
				if got := edge.Meta[basetypes.MetaDeclaredType]; got != tt.declared {
					t.Fatalf("declared return type = %#v, want %q", got, tt.declared)
				}
				if target := basetypes.ToNodeFromID(edge.To); target.Name != tt.base {
					t.Fatalf("return target = %q, want %q", target.Name, tt.base)
				}
				if tt.depth > 0 && edge.Meta[basetypes.MetaPointerDepth] != tt.depth {
					t.Fatalf("pointer depth = %#v, want %d", edge.Meta[basetypes.MetaPointerDepth], tt.depth)
				}
				return
			}
			t.Fatal("missing return type edge")
		})
	}
}

// TestCPointerReturnPrototypesAreFunctions excludes function-pointer variables.
func TestCPointerReturnPrototypesAreFunctions(t *testing.T) {
	source := []byte("int *lookup(void);\nint **lookup_many(void);\nint (*callback)(int);\n")
	result, err := NewCExtractor().Extract("prototypes.h", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"lookup": 1, "lookup_many": 2}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindFunction {
			continue
		}
		if node.Name == "callback" {
			t.Fatal("function pointer variable emitted as function prototype")
		}
		if _, ok := want[node.Name]; !ok {
			continue
		}
		if node.Meta[basetypes.MetaPrototype] != true {
			t.Fatalf("%s missing prototype metadata", node.Name)
		}
		found := false
		for _, edge := range result.Edges {
			if edge != nil && edge.Kind == basetypes.EdgeReturns && edge.From == node.ID {
				if edge.Meta[basetypes.MetaPointerDepth] != want[node.Name] {
					t.Fatalf("%s return pointer depth = %#v", node.Name, edge.Meta[basetypes.MetaPointerDepth])
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("%s missing return type edge", node.Name)
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing pointer-return prototypes: %#v", want)
	}
}
