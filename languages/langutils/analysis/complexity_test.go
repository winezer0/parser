package analysis_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/analysis"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

// TestAnalyze verifies the shared traversal and unsupported-language boundary.
func TestAnalyze(t *testing.T) {
	tests := []struct {
		name, language string
		body           bool
		want           analysis.ComplexityMetrics
		wantOK         bool
	}{
		{
			name: "nested decisions and loops", language: basetypes.LanguageGo, body: true, wantOK: true,
			want: analysis.ComplexityMetrics{Cyclomatic: 4, Cognitive: 6, LoopDepth: 2, Lines: 7},
		},
		{name: "unsupported language", language: "unsupported", body: true},
		{name: "nil body", language: basetypes.LanguageGo},
	}
	body := parseGoBody(t, []byte("package main\nfunc run(x int) {\n if x > 0 {\n  for i := 0; i < x; i++ {\n   for j := 0; j < i; j++ {}\n  }\n }\n}\n"))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var input = body
			if !tt.body {
				input = nil
			}
			got, ok := analysis.Analyze(input, tt.language)
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("Analyze() = (%#v, %t), want (%#v, %t)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

// TestApply verifies canonical metric metadata creation.
func TestApply(t *testing.T) {
	node := &basetypes.Node{}
	want := analysis.ComplexityMetrics{Cyclomatic: 3, Cognitive: 4, LoopDepth: 2, Lines: 9}
	analysis.Apply(node, want)
	checks := map[string]int{
		basetypes.MetaComplexity: want.Cyclomatic, basetypes.MetaCognitive: want.Cognitive,
		basetypes.MetaLoopDepth: want.LoopDepth, basetypes.MetaLinesOfCode: want.Lines,
	}
	for key, value := range checks {
		if got := node.Meta[key]; got != value {
			t.Fatalf("Meta[%q] = %#v, want %d", key, got, value)
		}
	}
	analysis.Apply(nil, want)
}

func parseGoBody(t *testing.T, source []byte) *sitter.Node {
	t.Helper()
	tree, err := prequery.ParseFile(source, golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tree.Close)
	root := tree.RootNode()
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child != nil && child.Type() == "function_declaration" {
			return child.ChildByFieldName("body")
		}
	}
	t.Fatal("function body not found")
	return nil
}
