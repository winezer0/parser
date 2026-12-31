package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestKotlinAnonymousFunctionCallUsesCallableOwner(t *testing.T) {
	src := []byte(`class Box(var value: Int)
fun sink(value: Int) {}
fun run(first: Box, second: Box) { val action = fun() { sink(first.value) }; val action2 = fun() { sink(second.value) } }
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(mode.options).Extract("anonymous.kt", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			closures := map[string]bool{}
			var outerID string
			for _, node := range result.Nodes {
				if node == nil || node.FilePath != "anonymous.kt" {
					continue
				}
				if node.Kind == basetypes.KindClosure {
					closures[node.ID] = true
				}
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					outerID = node.ID
				}
			}
			if len(closures) != 2 || outerID == "" {
				t.Fatalf("closures=%v outer=%q, want two closures and outer callable", closures, outerID)
			}
			callEdges := 0
			fieldReads := 0
			callOwners := map[string]bool{}
			readOwners := map[string]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && result.EdgeTargetIdentity(edge).Name == "sink" {
					callEdges++
					if !closures[edge.From] {
						t.Errorf("sink call owner=%q is not an anonymous function (outer=%q)", edge.From, outerID)
					}
					callOwners[edge.From] = true
				}
				if edge.Kind == basetypes.EdgeReads {
					target := result.EdgeTargetIdentity(edge)
					if target.Name == "value" && target.TypeName == "Box" {
						fieldReads++
						if !closures[edge.From] || edge.SourceCol <= 0 {
							t.Errorf("anonymous function field read=%#v target=%#v", edge, target)
						}
						readOwners[edge.From] = true
					}
				}
			}
			if callEdges != 2 || fieldReads != 2 || len(callOwners) != 2 || len(readOwners) != 2 {
				t.Errorf("anonymous function calls=%d/%d owners, field reads=%d/%d owners, want two each", callEdges, len(callOwners), fieldReads, len(readOwners))
			}
		})
	}
}
