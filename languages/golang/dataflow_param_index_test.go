package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestBuildGoParamIDsByFuncKeepsIndexedAndFallbackBindingsAligned verifies both parameter lookup paths.
func TestBuildGoParamIDsByFuncKeepsIndexedAndFallbackBindingsAligned(t *testing.T) {
	const source = `package sample
func first(left string, right int) {}
func second(value bool) {}`
	result, err := NewGoExtractor().Extract("params.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	ownerByName := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			ownerByName[node.Name] = node.ID
		}
	}
	if ownerByName["first"] == "" || ownerByName["second"] == "" {
		t.Fatalf("function owners=%v", ownerByName)
	}
	indexed := buildGoParamIDsByFunc(result, "params.go")
	fallbackResult := &basetypes.ExtractionResult{Nodes: result.Nodes, Edges: result.Edges}
	fallback := buildGoParamIDsByFunc(fallbackResult, "params.go")
	for owner, wantNames := range map[string][]string{
		ownerByName["first"]:  {"left", "right"},
		ownerByName["second"]: {"value"},
	} {
		for _, name := range wantNames {
			if len(indexed[owner][name]) != 1 || len(fallback[owner][name]) != 1 || indexed[owner][name][0] != fallback[owner][name][0] {
				t.Fatalf("owner=%q name=%q indexed=%v fallback=%v", owner, name, indexed[owner][name], fallback[owner][name])
			}
		}
	}
	if got := buildGoParamIDsByFunc(nil, "params.go"); len(got) != 0 {
		t.Fatalf("nil result bindings=%v", got)
	}
}
