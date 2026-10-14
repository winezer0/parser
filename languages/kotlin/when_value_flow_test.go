package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinWhenValueFlowKeepsBothBranchSources checks complete expression provenance.
func TestKotlinWhenValueFlowKeepsBothBranchSources(t *testing.T) {
	const source = "fun choose(flag: Int, left: Int, right: Int) {\n val value = when (flag) { 1 -> left; else -> right }\n}\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.options).Extract("when.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			ids := map[string]string{}
			for _, node := range result.Nodes {
				if node != nil && (node.Kind == basetypes.KindParam || node.Kind == basetypes.KindLocal) {
					ids[node.Name] = node.ID
				}
			}
			if ids["left"] == "" || ids["right"] == "" || ids["value"] == "" {
				t.Fatalf("missing nodes: %#v", ids)
			}
			flow := map[string]bool{}
			for _, edge := range result.Edges {
				if edge != nil && edge.Kind == basetypes.EdgeValueFlow && edge.To == ids["value"] {
					flow[edge.From] = true
				}
			}
			if !flow[ids["left"]] || !flow[ids["right"]] {
				t.Fatalf("when value flow = %#v, want both branches", flow)
			}
		})
	}
}
