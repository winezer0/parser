package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

func TestExtractDynamicImportedCallRespectsLexicalShadowing(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "parameter", body: `function handler(api: Record<string, () => void>) { api["run"](); }`},
		{name: "local const", body: `function handler() { const api = localAPI; api["run"](); }`},
		{name: "nested block", body: `function handler() { { let api = localAPI; api["run"](); } }`},
		{name: "var in nested block", body: `function handler() { if (ready) { var api = localAPI; } api["run"](); }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			src := []byte("import * as api from \"./lib\";\n" + test.body)
			result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			edge := findTSDynamicCallEdge(t, result, "run")
			target := basetypes.ToNodeFromID(edge.To)
			if target.PkgName != "" || target.ImportType != "" {
				t.Fatalf("shadowed target retained import binding: %#v", target)
			}
			if _, ok := edge.Meta[basetypes.MetaImportPath]; ok {
				t.Fatalf("shadowed edge retained import metadata: %#v", edge.Meta)
			}
			if edge.Meta[basetypes.MetaImportShadowed] != true {
				t.Fatalf("shadowed edge did not preserve negative binding evidence: %#v", edge.Meta)
			}
			fact := dynamicdispatch.FactFromEdge(edge)
			if fact.Receiver != "api" || fact.Key != "run" || target.IsResolved {
				t.Fatalf("dynamic boundary was not preserved: target=%#v fact=%#v", target, fact)
			}
		})
	}
}

func TestExtractDynamicImportedCallOutsideNestedShadowKeepsBinding(t *testing.T) {
	src := []byte(`import * as api from "./lib";
function handler() {
    { const api = localAPI; api["stop"](); }
    api["run"]();
}`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	edge := findTSDynamicCallEdge(t, result, "run")
	target := basetypes.ToNodeFromID(edge.To)
	if target.PkgName != "./lib" || edge.Meta[basetypes.MetaImportPath] != "./lib" {
		t.Fatalf("visible import binding was lost: target=%#v meta=%#v", target, edge.Meta)
	}
}

func findTSDynamicCallEdge(t *testing.T, result *basetypes.ExtractionResult, key string) *basetypes.Edge {
	t.Helper()
	for _, edge := range result.Edges {
		fact := dynamicdispatch.FactFromEdge(edge)
		if edge.Kind == basetypes.EdgeCalls && fact.Key == key {
			return edge
		}
	}
	t.Fatalf("dynamic call %q not found", key)
	return nil
}
