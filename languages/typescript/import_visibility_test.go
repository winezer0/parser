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

// TestTSStaticImportsRespectLexicalShadowing checks direct, constructor, and member calls.
func TestTSStaticImportsRespectLexicalShadowing(t *testing.T) {
	src := []byte(`import { send as dispatch, Box } from "./lib";
import * as api from "./api";
function local(dispatch: (v: string) => void, Box: new () => object, api: {send(v: string): void}) {
  dispatch("x"); new Box(); api.send("x");
}
function imported() { dispatch("y"); new Box(); api.send("y"); }`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || (edge.Line != 4 && edge.Line != 6) {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		seen[edge.Line]++
		if edge.Line == 4 && (target.PkgName != "" || target.ImportType != "") {
			t.Errorf("shadowed call retains import: %#v", target)
		}
		if edge.Line == 4 && target.NodeKind == basetypes.KindType && edge.Meta[basetypes.MetaImportShadowed] != true {
			t.Errorf("shadowed constructor lost negative import evidence: %#v", edge.Meta)
		}
		if edge.Line == 6 && target.PkgName == "" {
			t.Errorf("visible import lost: %#v", target)
		}
	}
	if seen[4] != 3 || seen[6] != 3 {
		t.Fatalf("call counts=%v", seen)
	}
}

// TestTSImportedMemberUsesTheVisibleLoopBinding checks loop-scoped shadowing.
func TestTSImportedMemberUsesTheVisibleLoopBinding(t *testing.T) {
	src := []byte(`import * as api from "./api";
function run(items: any[]) {
  for (const api of items) { api.send("local"); }
  api.send("imported");
}`)
	result, err := NewTypeScriptExtractor().Extract("loop.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || (edge.Line != 3 && edge.Line != 4) {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if edge.Line == 3 && target.PkgName != "" {
			t.Errorf("loop binding borrowed import: %#v", target)
		}
		if edge.Line == 4 && target.PkgName != "./api" {
			t.Errorf("outer import lost: %#v", target)
		}
		seen[edge.Line] = true
	}
	if !seen[3] || !seen[4] {
		t.Fatalf("missing call sites=%v", seen)
	}
}

// TestTSNamedFunctionExpressionShadowsImportInsideItsBody checks the self binding.
func TestTSNamedFunctionExpressionShadowsImportInsideItsBody(t *testing.T) {
	src := []byte(`import * as api from "./lib";
function host() {
  const wrapper = function api() { api["run"](); };
  api["run"]();
}`)
	result, err := NewTypeScriptExtractor().Extract("named-expression.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || (edge.Line != 3 && edge.Line != 4) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key != "run" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if edge.Line == 3 && (target.PkgName != "" || edge.Meta[basetypes.MetaImportPath] != nil) {
			t.Fatalf("function self binding borrowed import: target=%#v edge=%#v", target, edge)
		}
		if edge.Line == 4 && target.PkgName != "./lib" {
			t.Fatalf("outer import lost: %#v", target)
		}
		seen[edge.Line] = true
	}
	if !seen[3] || !seen[4] {
		t.Fatalf("missing dynamic calls: %v", seen)
	}
}

// TestTSNamedClassExpressionShadowsImportInsideItsBody checks class self binding.
func TestTSNamedClassExpressionShadowsImportInsideItsBody(t *testing.T) {
	src := []byte(`import * as api from "./lib";
function host() {
  const Box = class api { static run() { api["run"](); } };
  api["run"]();
  return Box;
}`)
	result, err := NewTypeScriptExtractor().Extract("named-class.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || (edge.Line != 3 && edge.Line != 4) {
			continue
		}
		if dynamicdispatch.FactFromEdge(edge).Key != "run" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if edge.Line == 3 && (target.PkgName != "" || edge.Meta[basetypes.MetaImportPath] != nil) {
			t.Fatalf("class self binding borrowed import: target=%#v edge=%#v", target, edge)
		}
		if edge.Line == 4 && target.PkgName != "./lib" {
			t.Fatalf("outer import lost: %#v", target)
		}
		seen[edge.Line] = true
	}
	if !seen[3] || !seen[4] {
		t.Fatalf("missing class/outer calls: %v", seen)
	}
}

// TestTSBlockClassDeclarationShadowsImport checks the class name in its block.
func TestTSBlockClassDeclarationShadowsImport(t *testing.T) {
	src := []byte(`import * as api from "./lib";
function host() {
  { class api { static run() {} } api["run"](); }
  api["run"]();
}`)
	result, err := NewTypeScriptExtractor().Extract("block-class.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || (edge.Line != 3 && edge.Line != 4) {
			continue
		}
		if dynamicdispatch.FactFromEdge(edge).Key != "run" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if edge.Line == 3 && target.PkgName != "" {
			t.Fatalf("block class call borrowed import: %#v", target)
		}
		if edge.Line == 4 && target.PkgName != "./lib" {
			t.Fatalf("outer import lost: %#v", target)
		}
		seen[edge.Line] = true
	}
	if !seen[3] || !seen[4] {
		t.Fatalf("missing block/outer calls: %v", seen)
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
