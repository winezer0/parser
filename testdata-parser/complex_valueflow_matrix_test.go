package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

// TestSingleFileLoopValueFlowMatrix verifies that control-flow nesting does
// not lose the real call source when a call result is assigned inside a loop.
// This remains parser-local; resolver is responsible for cross-file binding.
func TestSingleFileLoopValueFlowMatrix(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
	}{
		{name: "go", path: "sample.go", src: "package p\nfunc source(x int) int { return x }\nfunc driver(items []int) int { result := 0; for _, item := range items { if item > 0 { result = source(item) } }; return result }\n"},
		{name: "javascript", path: "sample.js", src: "function source(x) { return x; }\nfunction driver(items) { let result = 0; for (const item of items) { if (item > 0) { result = source(item); } } return result; }\n"},
		{name: "python", path: "sample.py", src: "def source(x):\n    return x\ndef driver(items):\n    result = 0\n    for item in items:\n        if item > 0:\n            result = source(item)\n    return result\n"},
		{name: "rust", path: "sample.rs", src: "fn source(x: i32) -> i32 { x }\nfn driver(items: &[i32]) -> i32 { let mut result = 0; for item in items { if *item > 0 { result = source(*item); } } result }\n"},
		{name: "typescript", path: "sample.ts", src: "function source(x: number): number { return x; }\nfunction driver(items: number[]): number { let result = 0; for (const item of items) { if (item > 0) { result = source(item); } } return result; }\n"},
	}

	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
					continue
				}
				from := basetypes.ParseToNode(edge.From)
				to := basetypes.ParseToNode(edge.To)
				if from.Name == "source" && to.Name == "result" {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("missing loop returns_to source -> result; nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
			}
		})
	}
}
