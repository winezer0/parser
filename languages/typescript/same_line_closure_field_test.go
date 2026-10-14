package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSSameLineClosureFieldOwners keeps field writes on their lexical callable.
func TestTSSameLineClosureFieldOwners(t *testing.T) {
	line := "function outer(b: Box){ const inner=()=>{b.value=1};b.value=2 }"
	src := []byte("class Box { value = 0; }\n" + line)
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "structural", opts: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("field-owner.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var outerID, closureID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "outer" {
					outerID = node.ID
				}
				if node.Kind == basetypes.KindClosure && node.StartLine == 2 {
					closureID = node.ID
				}
			}
			fieldID := tsFindFieldNodeID(result, "Box", "value")
			if outerID == "" || closureID == "" || fieldID == "" {
				t.Fatalf("missing endpoints: outer=%q closure=%q field=%q", outerID, closureID, fieldID)
			}
			owners := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeWrites && edge.To == fieldID && edge.Line == 2 {
					owners[edge.SourceCol] = edge.From
				}
			}
			innerCol := strings.Index(line, "b.value=1") + 1
			outerCol := strings.Index(line, "b.value=2") + 1
			if len(owners) != 2 || owners[innerCol] != closureID || owners[outerCol] != outerID {
				t.Fatalf("field write owners=%v; inner=%q at %d outer=%q at %d", owners, closureID, innerCol, outerID, outerCol)
			}
		})
	}
}
