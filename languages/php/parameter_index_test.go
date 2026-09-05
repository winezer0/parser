package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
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
	NewPhpHandler().emitPhpDataflow(em.FilePath, src, em, phpFlowBase, nil, nil, nil, nil)
	if result.Quality.DiagnosticCount(basetypes.DiagnosticBindingLookupFailed) != 1 || result.Quality.OverallStatus != basetypes.StageStatusPartial {
		t.Fatalf("quality=%#v, want one partial binding lookup diagnostic", result.Quality)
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
	walker := &phpFlowWalker{ownerID: "missing-owner", src: src, em: em, scope: newPhpFlowScope()}
	walker.seedPhpParams(function)
	if result.Quality.DiagnosticCount(basetypes.DiagnosticBindingLookupFailed) != 1 || result.Quality.OverallStatus != basetypes.StageStatusPartial {
		t.Fatalf("quality=%#v, want one partial missing-parameter diagnostic", result.Quality)
	}
	if len(result.Nodes) != 0 || len(result.Edges) != 0 || len(walker.scope.bindings) != 0 {
		t.Fatalf("nodes=%d edges=%d bindings=%v, missing parameter must not fabricate graph facts", len(result.Nodes), len(result.Edges), walker.scope.bindings)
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
