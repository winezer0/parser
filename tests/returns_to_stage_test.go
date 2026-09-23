package tests_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/pipeline"
)

func TestBaseValueFlowReturnCallFactsAcrossLanguages(t *testing.T) {
	tests := []struct {
		name       string
		filePath   string
		source     []byte
		newHandler func() pipeline.NodeHandler
	}{
		{"c", "sample.c", []byte("int sink(int value); int run(int value) { return sink(value); }"), func() pipeline.NodeHandler { return c_lang.NewCHandler() }},
		{"cpp", "sample.cpp", []byte("int sink(int value); int run(int value) { return sink(value); }"), func() pipeline.NodeHandler { return cpp.NewCppHandler() }},
		{"csharp", "sample.cs", []byte("class C { extern static int Sink(int value); int Run(int value) { return Sink(value); } }"), func() pipeline.NodeHandler { return csharp.NewCSharpHandler() }},
		{"golang", "sample.go", []byte("package sample\nfunc sink(value string) string\nfunc run(value string) string { return sink(value) }"), func() pipeline.NodeHandler { return golang.NewGoHandler() }},
		{"java", "sample.java", []byte("abstract class C { abstract int sink(int value); int run(int value) { return sink(value); } }"), func() pipeline.NodeHandler { return java.NewJavaHandler() }},
		{"javascript", "sample.js", []byte("function run(value) { return sink(value); }"), func() pipeline.NodeHandler { return javascript.NewJSHandler() }},
		{"kotlin", "sample.kt", []byte("external fun sink(value: String): String\nfun run(value: String): String { return sink(value) }"), func() pipeline.NodeHandler { return kotlin.NewKtHandler() }},
		{"php", "sample.php", []byte("<?php function run($value) { return sink($value); }"), func() pipeline.NodeHandler { return php.NewPhpHandler() }},
		{"python", "sample.py", []byte("def run(value):\n    return sink(value)\n"), func() pipeline.NodeHandler { return python.NewPyHandler() }},
		{"rust", "sample.rs", []byte("extern \"C\" { fn sink(value: String) -> String; } fn run(value: String) -> String { return sink(value); }"), func() pipeline.NodeHandler { return rust.NewRustHandler() }},
		{"typescript", "sample.ts", []byte("declare function sink(value: string): string; function run(value: string): string { return sink(value); }"), func() pipeline.NodeHandler { return typescript.NewTSHandler() }},
	}
	options := pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{
		pipeline.StageFullValueFlow: true,
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := pipeline.NewExtractPipelineWithOptions(tt.newHandler(), options)
			for _, stage := range []pipeline.StageID{
				pipeline.StageStructuralFacts,
				pipeline.StageBaseValueFlow,
				pipeline.StageFullValueFlow,
			} {
				if !extractor.SupportsStage(stage) {
					t.Fatalf("%s stage should be supported", stage)
				}
			}
			if extractor.SupportsStage(pipeline.StageContracts) {
				t.Fatal("contracts stage is not implemented by the built-in handlers")
			}
			result, err := extractor.Extract(tt.filePath, tt.source, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !hasEdgeKind(result.Edges, basetypes.EdgeReturnsTo) {
				t.Fatal("returns_to edge should remain available")
			}
			if !hasEdgeKind(result.Edges, basetypes.EdgeArgOf) {
				t.Fatal("return call argument should produce arg_of")
			}
			if hasEdgeKind(result.Edges, basetypes.EdgeValueFlow) {
				t.Fatal("value_flow edge should be disabled")
			}
			if !hasStage(result.Timing.Stages, basetypes.StageBaseValueFlow) {
				t.Fatal("base value flow stage timing should be recorded")
			}
		})
	}
}

func hasEdgeKind(edges []*basetypes.Edge, want basetypes.EdgeKind) bool {
	for _, edge := range edges {
		if edge != nil && edge.Kind == want {
			return true
		}
	}
	return false
}

func hasStage(stages []basetypes.StageTiming, want basetypes.StageID) bool {
	for _, stage := range stages {
		if stage.ID == want {
			return true
		}
	}
	return false
}
