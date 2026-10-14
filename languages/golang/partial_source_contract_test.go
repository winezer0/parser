package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoPartialSourcePreservesCompleteDeclarations keeps editor-time incomplete syntax from corrupting valid declarations.
func TestGoPartialSourcePreservesCompleteDeclarations(t *testing.T) {
	for _, tail := range []string{
		`func broken(value`, `func broken(){ target. }`, `func broken(){ target.Call( }`,
		`type Broken struct { Name`, `type Broken interface { Read(`, `func broken[T interface{`,
		`func broken(){ values := []Item{`, `func broken(){ if value := factory();`,
		`func broken(){ return`, `func broken(){ client.RegisterActivityWithOptions(activity, Options{Name:`,
		`func broken(){ target.Field-- }`, `func broken(){ target.Field += input }`,
		`func broken(){ *target = input }`, `func broken(){ missing[0] = input }`,
		`func broken(){ _, x := unknown(); _ = x }`,
		`func broken(){ var x = }`, `func broken(){ var x, y Item = input }`,
		`func broken(){ go }`, `func broken(){ defer }`,
		`func broken(){ var values chan string; values <- }`,
		`func broken(){ value := <-; _ = value }`,
		`func broken(){ value := (<-missing); _ = value }`,
		`func broken(){ value := missing.Field; _ = value }`,
		`func broken(){ value := missing[0]; _ = value }`,
		`func broken(){ value := &missing; _ = value }`,
		`func broken(){ value := func(){}(); _ = value }`,
		`func broken(){ func(){}(missing) }`,
	} {
		t.Run(tail, func(t *testing.T) {
			for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
				result, err := NewGoExtractorWithOptions(options).Extract("partial.go", []byte("package demo\nfunc Complete(value string) string { return value }\n"+tail), nil)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, node := range result.Nodes {
					if node.Kind == basetypes.KindFunction && node.Name == "Complete" {
						found = true
						if node.StartLine != 2 {
							t.Fatalf("complete declaration moved to %d", node.StartLine)
						}
					}
				}
				if !found {
					t.Fatal("complete function lost after incomplete trailing syntax")
				}
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeCalls {
						target := basetypes.ToNodeFromID(edge.To)
						if target.Name == "" && target.Method == "" {
							t.Fatalf("incomplete syntax created unnamed call: %#v", target)
						}
					}
				}
			}
		})
	}
}
