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

func TestReturnsToStageAcrossLanguages(t *testing.T) {
	tests := []struct {
		name       string
		filePath   string
		source     []byte
		newHandler func() pipeline.NodeHandler
	}{
		{"c", "sample.c", []byte("int run() { return 1; }"), func() pipeline.NodeHandler { return c_lang.NewCHandler() }},
		{"cpp", "sample.cpp", []byte("int source(); int run() { int x = source(); }"), func() pipeline.NodeHandler { return cpp.NewCppHandler() }},
		{"csharp", "sample.cs", []byte("class C { int Run() { return 1; } }"), func() pipeline.NodeHandler { return csharp.NewCSharpHandler() }},
		{"golang", "sample.go", []byte("package sample\nfunc source() int { return 1 }\nfunc run() { value := source() }"), func() pipeline.NodeHandler { return golang.NewGoHandler() }},
		{"java", "sample.java", []byte("class C { int run() { return 1; } }"), func() pipeline.NodeHandler { return java.NewJavaHandler() }},
		{"javascript", "sample.js", []byte("function source() { return 1; } function run() { const x = source(); }"), func() pipeline.NodeHandler { return javascript.NewJSHandler() }},
		{"kotlin", "sample.kt", []byte("fun source(): Int = 1\nfun run() { val x = source() }"), func() pipeline.NodeHandler { return kotlin.NewKtHandler() }},
		{"php", "sample.php", []byte("<?php function run() { return 1; }"), func() pipeline.NodeHandler { return php.NewPhpHandler() }},
		{"python", "sample.py", []byte("def run():\n    return 1\n"), func() pipeline.NodeHandler { return python.NewPyHandler() }},
		{"rust", "sample.rs", []byte("fn run() -> i32 { return 1; }"), func() pipeline.NodeHandler { return rust.NewRustHandler() }},
		{"typescript", "sample.ts", []byte("function source(): number { return 1; } function run() { const x = source(); }"), func() pipeline.NodeHandler { return typescript.NewTSHandler() }},
	}
	options := pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{
		pipeline.StageValueFlow: true,
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := pipeline.NewExtractPipelineWithOptions(tt.newHandler(), options)
			for _, stage := range []pipeline.StageID{
				pipeline.StageStructuralFacts,
				pipeline.StageBaseValueFlow,
				pipeline.StageValueFlow,
				pipeline.StageReturnsTo,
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
			if hasEdgeKind(result.Edges, basetypes.EdgeValueFlow) {
				t.Fatal("value_flow edge should be disabled")
			}
			if !hasStage(result.Timing.Stages, basetypes.StageReturnsTo) && !hasStage(result.Timing.Stages, basetypes.StageBaseValueFlow) {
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
