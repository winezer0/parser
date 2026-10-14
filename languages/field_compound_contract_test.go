package languages_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/pipeline"
)

// TestCppAndCSharpCompoundFieldContract checks read-modify-write site identity.
func TestCppAndCSharpCompoundFieldContract(t *testing.T) {
	for _, tc := range []struct {
		name, file, source, owner string
		extract                   func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{name: "cpp", file: "compound.cpp", owner: "run", extract: cpp.NewCppExtractorWithOptions,
			source: "class Item { public: int x; };\nvoid run() {\n Item p;\n p.x += 1;\n ++p.x;\n p.x++;\n p.x = 2;\n}"},
		{name: "csharp", file: "compound.cs", owner: "Run", extract: csharp.NewCSharpExtractorWithOptions,
			source: "public class Item { public int x; }\npublic class Runner { public void Run() {\n Item p = null;\n p.x += 1;\n ++p.x;\n p.x++;\n p.x = 2;\n} }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []struct {
				name    string
				options pipeline.ExtractOptions
			}{
				{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
				{name: "base", options: pipeline.DefaultExtractOptions()},
				{name: "full", options: pipeline.FullValueFlowOptions()},
				{name: "full-only", options: pipeline.ExtractOptions{
					EnabledStages:  map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
					DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
				}},
				{name: "full-only-unselected", options: pipeline.ExtractOptions{
					EnabledStages:           map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
					DisabledStages:          map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
					FullValueFlowCandidates: []string{(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "not_selected", FilePath: "absent", IsResolved: true}).ToNodeID()},
				}},
			} {
				t.Run(mode.name, func(t *testing.T) {
					result, err := tc.extract(mode.options).Extract(tc.file, []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					ownerID := ""
					for _, node := range result.Nodes {
						if node.Name == tc.owner && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) {
							ownerID = node.ID
						}
					}
					if ownerID == "" {
						t.Fatalf("missing callable %q", tc.owner)
					}
					want := map[int]map[basetypes.EdgeKind]int{
						4: {basetypes.EdgeReads: 1, basetypes.EdgeWrites: 1},
						5: {basetypes.EdgeReads: 1, basetypes.EdgeWrites: 1},
						6: {basetypes.EdgeReads: 1, basetypes.EdgeWrites: 1},
						7: {basetypes.EdgeReads: 0, basetypes.EdgeWrites: 1},
					}
					seen := map[int]map[basetypes.EdgeKind]int{}
					fieldID := ""
					for _, edge := range result.Edges {
						if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
							continue
						}
						if _, ok := want[edge.Line]; !ok {
							continue
						}
						col := 2
						if edge.Line == 5 {
							col = 4
						}
						if edge.From != ownerID || edge.SourceFile != tc.file || edge.SourceCol != col || basetypes.ToNodeFromID(edge.To).Name != "x" || basetypes.ToNodeFromID(edge.To).NodeKind != basetypes.KindField {
							t.Errorf("unexpected field fact: %#v", edge)
						}
						if fieldID != "" && edge.To != fieldID {
							t.Errorf("field target differs: %q vs %q", fieldID, edge.To)
						}
						fieldID = edge.To
						if seen[edge.Line] == nil {
							seen[edge.Line] = map[basetypes.EdgeKind]int{}
						}
						seen[edge.Line][edge.Kind]++
					}
					for line, kinds := range want {
						for kind, count := range kinds {
							if seen[line][kind] != count {
								t.Errorf("line %d %s = %d, want %d", line, kind, seen[line][kind], count)
							}
						}
					}
				})
			}
		})
	}
}

// TestPythonAugmentedFieldContract requires both directions at one attribute site.
func TestPythonAugmentedFieldContract(t *testing.T) {
	const source = "class Item:\n    def run(self):\n        self.x = 0\n        self.x += 1\n"
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
		{name: "full-only", options: pipeline.ExtractOptions{
			EnabledStages:  map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
			DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
		}},
		{name: "full-only-unselected", options: pipeline.ExtractOptions{
			EnabledStages:           map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
			DisabledStages:          map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
			FullValueFlowCandidates: []string{(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "not_selected", FilePath: "absent", IsResolved: true}).ToNodeID()},
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := python.NewPythonExtractorWithOptions(mode.options).Extract("compound.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, field := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "run" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "x" {
					field = node.ID
				}
			}
			if owner == "" || field == "" {
				t.Fatalf("missing owner or field: owner=%q field=%q", owner, field)
			}
			seen := map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if edge.Line != 4 {
					continue
				}
				if edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites {
					seen[edge.Kind]++
					if edge.From != owner || edge.To != field || edge.SourceFile != "compound.py" || edge.SourceCol != 9 {
						t.Errorf("field site = %#v, want line 4 column 9", edge)
					}
				}
			}
			if seen[basetypes.EdgeReads] != 1 || seen[basetypes.EdgeWrites] != 1 {
				t.Errorf("augmented field facts = %#v, want one read and one write", seen)
			}
		})
	}
}
