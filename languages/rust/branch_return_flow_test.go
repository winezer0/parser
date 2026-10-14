package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlyBranchReturnsKeepBothSources checks if and match alternatives.
func TestRustFullOnlyBranchReturnsKeepBothSources(t *testing.T) {
	const source = `fn choose(flag: bool, left: i32, right: i32) -> i32 { return if flag { left } else { right }; }
fn pick(flag: bool, left: i32, right: i32) -> i32 { return match flag { true => left, false => right }; }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("branch-return.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	params := map[string]map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "choose" || node.Name == "pick") {
			owners[node.Name] = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeParamOf {
			continue
		}
		for _, node := range result.Nodes {
			if node.ID != edge.From || node.Kind != basetypes.KindParam {
				continue
			}
			if params[edge.To] == nil {
				params[edge.To] = map[string]string{}
			}
			params[edge.To][node.Name] = node.ID
		}
	}
	for _, name := range []string{"choose", "pick"} {
		owner := owners[name]
		if owner == "" || params[owner]["left"] == "" || params[owner]["right"] == "" {
			t.Fatalf("missing %s owner/parameters", name)
		}
		seen := map[string]bool{}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
				seen[edge.From] = true
			}
		}
		if !seen[params[owner]["left"]] || !seen[params[owner]["right"]] {
			t.Fatalf("%s return sources=%v", name, seen)
		}
	}
}
