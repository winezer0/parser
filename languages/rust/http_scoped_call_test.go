package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustScopedHTTPCallUsesPackageEvidence checks scoped function categories.
func TestRustScopedHTTPCallUsesPackageEvidence(t *testing.T) {
	src := []byte(`fn run(url: &str) {
    reqwest::get(url);
    fake::get(url);
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("Http.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line < 2 || edge.Line > 3 {
					continue
				}
				seen[edge.Line] = true
				category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
				if edge.Line == 2 && category != rustSemanticHTTPClient {
					t.Errorf("reqwest category=%q", category)
				}
				if edge.Line == 3 && category != "" {
					t.Errorf("fake category=%q", category)
				}
			}
			if !seen[2] || !seen[3] {
				t.Fatalf("arguments=%v", seen)
			}
		})
	}
}

// TestRustFieldHTTPCallRejectsSubstringReceivers prevents spelling-only classifications.
func TestRustFieldHTTPCallRejectsSubstringReceivers(t *testing.T) {
	src := []byte(`fn run(url: &str) {
    queryLogger.get(url);
    pathfinder.get(url);
    jsonClient.send(url);
    reqwestClient.get(url);
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("Receivers.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line < 2 || edge.Line > 5 {
					continue
				}
				seen[edge.Line] = true
				if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category != "" {
					t.Errorf("line %d category=%q", edge.Line, category)
				}
			}
			if len(seen) != 4 {
				t.Fatalf("arguments=%v", seen)
			}
		})
	}
}
