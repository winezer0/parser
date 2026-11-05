package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSCapturedFieldFlowsToArguments checks closure and enclosing call sites independently.
func TestTSCapturedFieldFlowsToArguments(t *testing.T) {
	line := "function outer(b: Box){ const inner=()=>{sink(b.value)};sink(b.value) }"
	src := []byte("class Box { value = 0; }\nfunction sink(v:number){}\n" + line)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: fullOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("captured-field.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			fieldID := tsFindFieldNodeID(result, "Box", "value")
			var outerID, closureID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "outer" {
					outerID = node.ID
				}
				if node.Kind == basetypes.KindClosure {
					closureID = node.ID
				}
			}
			if fieldID == "" || outerID == "" || closureID == "" {
				t.Fatalf("missing endpoints: field=%q outer=%q closure=%q", fieldID, outerID, closureID)
			}
			innerCol := strings.Index(line, "b.value") + 1
			outerCol := strings.LastIndex(line, "b.value") + 1
			reads := map[int]string{}
			var arguments int
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.To == fieldID && edge.Line == 3 {
					reads[edge.SourceCol] = edge.From
				}
				if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.From).Name == "$access_value" && edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
					arguments++
				}
			}
			if reads[innerCol] != closureID || reads[outerCol] != outerID || len(reads) != 2 || arguments != 2 {
				t.Fatalf("field reads=%v and arg_of count=%d; want inner=%q at %d outer=%q at %d", reads, arguments, closureID, innerCol, outerID, outerCol)
			}
		})
	}
}
