package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSStructuralFieldsAcrossFlowModes checks independent field facts and deduplication.
func TestTSStructuralFieldsAcrossFlowModes(t *testing.T) {
	const source = "class Box { value = 0; }\nfunction run() {\n const b = new Box();\n const x = b.value;\n b.value = 1; b.value += 2; b.value++;\n}\n"
	type site struct {
		kind basetypes.EdgeKind
		line int
		col  int
	}
	want := map[site]int{
		{basetypes.EdgeReads, 4, 12}:  1,
		{basetypes.EdgeWrites, 5, 2}:  1,
		{basetypes.EdgeReads, 5, 15}:  1,
		{basetypes.EdgeWrites, 5, 15}: 1,
		{basetypes.EdgeReads, 5, 29}:  1,
		{basetypes.EdgeWrites, 5, 29}: 1,
	}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.options).Extract("structural-fields.ts", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			fieldID := tsFindFieldNodeID(result, "Box", "value")
			if fieldID == "" {
				t.Fatal("missing Box.value")
			}
			ownerID := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					ownerID = node.ID
				}
			}
			if ownerID == "" {
				t.Fatal("missing run owner")
			}
			got := make(map[site]int)
			for _, edge := range result.Edges {
				if edge.To != fieldID || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
					continue
				}
				if edge.From != ownerID || edge.SourceFile != "structural-fields.ts" || edge.Meta[basetypes.MetaReceiverType] != "Box" {
					t.Errorf("wrong field edge identity: %#v", edge)
				}
				got[site{edge.Kind, edge.Line, edge.SourceCol}]++
			}
			if len(got) != len(want) {
				t.Fatalf("field sites = %#v, want %#v", got, want)
			}
			for key, count := range want {
				if got[key] != count {
					t.Errorf("field site %#v count = %d, want %d", key, got[key], count)
				}
			}
		})
	}
}

// TestTSClosureFieldsWithoutBaseFlow keeps arrow facts owned by the closure.
func TestTSClosureFieldsWithoutBaseFlow(t *testing.T) {
	const source = "class Box { value = 0; run() {\n const next = () => { this.value += 1; };\n return next();\n} }"
	options := pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}
	result, err := NewTypeScriptExtractorWithOptions(options).Extract("closure-fields.ts", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	fieldID := tsFindFieldNodeID(result, "Box", "value")
	closureID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	if fieldID == "" || closureID == "" {
		t.Fatalf("missing field or closure: field=%q closure=%q", fieldID, closureID)
	}
	counts := map[basetypes.EdgeKind]int{}
	for _, edge := range result.Edges {
		if edge.To != fieldID || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
			continue
		}
		if edge.From != closureID || edge.Line != 2 || edge.SourceCol != 23 {
			t.Errorf("wrong closure field edge: %#v", edge)
		}
		counts[edge.Kind]++
	}
	if counts[basetypes.EdgeReads] != 1 || counts[basetypes.EdgeWrites] != 1 {
		t.Fatalf("closure field facts = %#v, want one read and one write", counts)
	}
}
