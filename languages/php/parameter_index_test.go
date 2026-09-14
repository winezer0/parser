package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	phpgrammar "github.com/winezer0/parser/tsitter/php"
)

func TestPHPParameterDataflowConsumesP0Binding(t *testing.T) {
	result, err := NewPHPExtractor().Extract("parameter.php", []byte(`<?php function run($input) { $value = $input; return $value; }`), nil)
	if err != nil {
		t.Fatal(err)
	}
	paramID := nodeIDByKindAndName(result, basetypes.KindParam, "input")
	localID := nodeIDByKindAndName(result, basetypes.KindLocal, "value")
	if paramID == "" || localID == "" {
		t.Fatalf("param=%q local=%q, want both P0 parameter and dataflow local", paramID, localID)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeValueFlow && edge.From == paramID && edge.To == localID {
			return
		}
	}
	t.Fatalf("missing parameter-to-local value flow from %q to %q", paramID, localID)
}

func TestPHPDataflowRequiresP0FileFactIndex(t *testing.T) {
	src := []byte(`<?php function run($input) { return $input; }`)
	tree, err := prequery.ParseFile(src, phpgrammar.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	result := &basetypes.ExtractionResult{Quality: basetypes.NewFileQualitySummary("parameter.php", basetypes.LanguagePHP)}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "parameter.php", Result: result, Language: basetypes.LanguagePHP})
	ctx := basetypes.NewHandlerCtx()
	ctx.BeginStageDiagnostics()
	NewPhpHandler().emitPhpDataflow(phpDataflowInput{filePath: em.FilePath, src: src, em: em, mode: phpFlowBase, ctx: ctx})
	diagnostics := ctx.TakeStageDiagnostics()
	if len(diagnostics) != 1 || diagnostics[0].Code != basetypes.DiagnosticBindingLookupFailed {
		t.Fatalf("diagnostics=%#v, want one binding lookup diagnostic", diagnostics)
	}
	if len(result.Nodes) != 0 || len(result.Edges) != 0 {
		t.Fatalf("nodes=%d edges=%d, missing index must not fabricate graph facts", len(result.Nodes), len(result.Edges))
	}
}

func TestPHPDataflowReportsMissingP0Parameter(t *testing.T) {
	src := []byte(`<?php function run($input) { return $input; }`)
	tree, err := prequery.ParseFile(src, phpgrammar.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	function := findPHPTestNode(tree.RootNode(), "function_definition")
	if function == nil {
		t.Fatal("missing function declaration in test syntax tree")
	}
	result := &basetypes.ExtractionResult{Quality: basetypes.NewFileQualitySummary("parameter.php", basetypes.LanguagePHP)}
	result.FileFactIndex = basetypes.BuildFileFactIndex(result)
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: tree.RootNode(), FilePath: "parameter.php", Result: result, Language: basetypes.LanguagePHP})
	ctx := basetypes.NewHandlerCtx()
	ctx.BeginStageDiagnostics()
	walker := &phpFlowWalker{ownerID: "missing-owner", filePath: em.FilePath, src: src, em: em, scope: newPhpFlowScope(), ctx: ctx}
	walker.seedPhpParams(function)
	diagnostics := ctx.TakeStageDiagnostics()
	if len(diagnostics) != 1 || diagnostics[0].Code != basetypes.DiagnosticBindingLookupFailed {
		t.Fatalf("diagnostics=%#v, want one missing-parameter diagnostic", diagnostics)
	}
	if len(result.Nodes) != 0 || len(result.Edges) != 0 || len(walker.scope.bindings) != 0 {
		t.Fatalf("nodes=%d edges=%d bindings=%v, missing parameter must not fabricate graph facts", len(result.Nodes), len(result.Edges), walker.scope.bindings)
	}
}

func TestPHPClosureParameterDataflowConsumesP0Binding(t *testing.T) {
	result, err := NewPHPExtractor().Extract("closure.php", []byte(`<?php function run() { $fn = function($input) { $value = $input; return $value; }; }`), nil)
	if err != nil {
		t.Fatal(err)
	}
	paramID := nodeIDByKindAndName(result, basetypes.KindParam, "input")
	localID := nodeIDByKindAndName(result, basetypes.KindLocal, "value")
	if paramID == "" || localID == "" {
		t.Fatalf("param=%q local=%q, want closure parameter and local", paramID, localID)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeValueFlow && edge.From == paramID && edge.To == localID {
			return
		}
	}
	t.Fatalf("missing closure parameter-to-local value flow from %q to %q", paramID, localID)
}

func TestPHPTopLevelClosureParameterDataflowConsumesP0Binding(t *testing.T) {
	result, err := NewPHPExtractor().Extract("top_level.php", []byte(`<?php $fn = function($input) { $value = $input; return $value; };`), nil)
	if err != nil {
		t.Fatal(err)
	}
	paramID := nodeIDByKindAndName(result, basetypes.KindParam, "input")
	localID := nodeIDByKindAndName(result, basetypes.KindLocal, "value")
	closureID := nodeIDByKindAndName(result, basetypes.KindClosure, langnaming.MakeClosureName(1))
	if paramID == "" || localID == "" || closureID == "" {
		t.Fatalf("closure=%q param=%q local=%q, want complete top-level closure facts", closureID, paramID, localID)
	}
	assertPHPEdge(t, result, basetypes.EdgeParamOf, paramID, closureID)
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeValueFlow && edge.From == paramID && edge.To == localID {
			return
		}
	}
	t.Fatalf("missing top-level closure parameter-to-local flow from %q to %q", paramID, localID)
}

func TestPHPCanonicalParameterForms(t *testing.T) {
	src := []byte(`<?php class C { function __construct(public int $field, &$reference, ...$rest) {} }`)
	result, err := NewPHPExtractor().Extract("forms.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"field": 0, "reference": 1, "rest": 2}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindParam {
			continue
		}
		ordinal, ok := want[node.Name]
		if !ok {
			continue
		}
		if node.Meta[basetypes.MetaPosition] != ordinal {
			t.Fatalf("parameter %q position=%v, want %d", node.Name, node.Meta[basetypes.MetaPosition], ordinal)
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing canonical parameter forms: %v", want)
	}
	if result.Quality.DiagnosticCount(basetypes.DiagnosticBindingLookupFailed) != 0 {
		t.Fatalf("unexpected binding diagnostics: %#v", result.Quality.Diagnostics)
	}
}

// nodeIDByKindAndName returns the matching test node ID.
func nodeIDByKindAndName(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) string {
	for _, node := range result.Nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node.ID
		}
	}
	return ""
}

// findPHPTestNode returns the first matching syntax node in depth-first order.
func findPHPTestNode(node *sitter.Node, nodeType string) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == nodeType {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if found := findPHPTestNode(node.NamedChild(i), nodeType); found != nil {
			return found
		}
	}
	return nil
}
