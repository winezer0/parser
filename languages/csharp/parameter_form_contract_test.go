package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpParameterFormsKeepNamesAndSlots covers parameter modifiers and terminal params arrays.
func TestCSharpParameterFormsKeepNamesAndSlots(t *testing.T) {
	const source = `class Service {
 int Run(ref int first, out int second, in int third, params int[] remaining) {
  second = first;
  return remaining[0] + third;
 }
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("params.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]int{"first": 1, "second": 2, "third": 3, "remaining": 4}
		for _, node := range result.Nodes {
			if node.Kind != basetypes.KindParam {
				continue
			}
			position, ok := want[node.Name]
			if !ok || node.Meta[basetypes.MetaPosition] != position {
				t.Errorf("parameter=%s metadata=%v", node.Name, node.Meta)
			}
			delete(want, node.Name)
		}
		if len(want) != 0 {
			t.Errorf("missing parameters=%v", want)
		}
	}
}

// TestCSharpOptionalParameterArity preserves required, optional and variadic bounds.
func TestCSharpOptionalParameterArity(t *testing.T) {
	const source = `class Service {
 int Optional(int required, int optional = 1) { return required; }
 int Variadic(int optional = 1, params int[] remaining) { return optional; }
}`
	result, err := NewCSharpExtractor().Extract("optional.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod {
			continue
		}
		seen[node.Name] = true
		if node.ArgCount == nil {
			t.Fatalf("missing arity for %s", node.Name)
		}
		for _, count := range []int{0, 1, 2, 3, 20} {
			want := node.Name == "Variadic" || count == 1 || count == 2
			if node.ArgCount.Contains(count) != want {
				t.Errorf("%s accepts %d: arity=%+v", node.Name, count, node.ArgCount)
			}
		}
	}
	if !seen["Optional"] || !seen["Variadic"] {
		t.Fatal("missing method signatures")
	}
}
