package languages_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/pipeline"
)

// TestGoRustCompoundFieldContract checks structural field facts in all flow modes.
func TestGoRustCompoundFieldContract(t *testing.T) {
	for _, tc := range []struct {
		name, file, source, owner, field, receiver string
		col, firstLine                             int
		resolved                                   bool
		extract                                    func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{
			name: "go", file: "compound.go", owner: "Run", field: "Count", receiver: "Box", col: 2, firstLine: 4, resolved: true,
			source:  "package sample\ntype Box struct { Count int }\nfunc (b *Box) Run() int {\n b.Count = 1\n b.Count += 2\n b.Count++\n b.Count--\n return b.Count\n}\n",
			extract: golang.NewGoExtractorWithOptions,
		},
		{
			name: "rust", file: "compound.rs", owner: "run", field: "count", receiver: "Box", col: 3, firstLine: 4, resolved: true,
			source:  "struct Box { count: i32 }\nimpl Box {\n fn run(&mut self) -> i32 {\n  self.count = 1;\n  self.count += 2;\n  self.count\n }\n}\n",
			extract: rust.NewRustExtractorWithOptions,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []struct {
				name    string
				options pipeline.ExtractOptions
			}{
				{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
				{name: "base", options: pipeline.DefaultExtractOptions()},
				{name: "full", options: pipeline.FullValueFlowOptions()},
			} {
				t.Run(mode.name, func(t *testing.T) {
					result, err := tc.extract(mode.options).Extract(tc.file, []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					ownerID, fieldID := "", ""
					for _, node := range result.Nodes {
						if node.Name == tc.owner && node.Kind == basetypes.KindMethod {
							ownerID = node.ID
						}
						if node.Name == tc.field && node.Kind == basetypes.KindField {
							fieldID = node.ID
						}
					}
					if ownerID == "" || fieldID == "" {
						t.Fatalf("missing owner or field: owner=%q field=%q", ownerID, fieldID)
					}
					want := map[int]map[basetypes.EdgeKind]int{
						tc.firstLine:     {basetypes.EdgeReads: 0, basetypes.EdgeWrites: 1},
						tc.firstLine + 1: {basetypes.EdgeReads: 1, basetypes.EdgeWrites: 1},
					}
					if tc.name == "go" {
						want[tc.firstLine+2] = map[basetypes.EdgeKind]int{basetypes.EdgeReads: 1, basetypes.EdgeWrites: 1}
						want[tc.firstLine+3] = map[basetypes.EdgeKind]int{basetypes.EdgeReads: 1, basetypes.EdgeWrites: 1}
						want[tc.firstLine+4] = map[basetypes.EdgeKind]int{basetypes.EdgeReads: 1, basetypes.EdgeWrites: 0}
					} else {
						want[tc.firstLine+2] = map[basetypes.EdgeKind]int{basetypes.EdgeReads: 1, basetypes.EdgeWrites: 0}
					}
					seen := map[int]map[basetypes.EdgeKind]int{}
					for _, edge := range result.Edges {
						if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
							continue
						}
						if _, ok := want[edge.Line]; !ok {
							continue
						}
						col := tc.col
						if tc.name == "go" && edge.Line == tc.firstLine+4 {
							col = 9
						}
						target := basetypes.ToNodeFromID(edge.To)
						if edge.From != ownerID || edge.SourceFile != tc.file || edge.SourceCol != col || target.NodeKind != basetypes.KindField || target.Name != tc.field || target.IsResolved != tc.resolved || edge.Meta[basetypes.MetaReceiverType] != tc.receiver {
							t.Errorf("unexpected field fact: %#v, target=%#v", edge, target)
						}
						if tc.resolved && edge.To != fieldID {
							t.Errorf("field target = %q, want %q", edge.To, fieldID)
						}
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

// TestGoRustCompoundReceiverIdentity keeps same-named fields bound to their own receiver types.
func TestGoRustCompoundReceiverIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, file, source, owner, field string
		lines                            [2]int
		col                              int
		extract                          func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{
			name: "go", file: "receivers.go", owner: "run", field: "Value", lines: [2]int{5, 6}, col: 2,
			source:  "package sample\ntype Left struct { Value int }\ntype Right struct { Value int }\nfunc run(l *Left, r *Right) {\n l.Value += 1\n r.Value += 1\n}\n",
			extract: golang.NewGoExtractorWithOptions,
		},
		{
			name: "rust", file: "receivers.rs", owner: "run", field: "value", lines: [2]int{6, 7}, col: 2,
			source:  "struct Left { value: i32 }\nstruct Right { value: i32 }\nfn run() {\n let mut l: Left = Left { value: 0 };\n let mut r: Right = Right { value: 0 };\n l.value += 1;\n r.value += 1;\n}\n",
			extract: rust.NewRustExtractorWithOptions,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []struct {
				name    string
				options pipeline.ExtractOptions
			}{
				{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
				{name: "base", options: pipeline.DefaultExtractOptions()},
				{name: "full", options: pipeline.FullValueFlowOptions()},
			} {
				t.Run(mode.name, func(t *testing.T) {
					result, err := tc.extract(mode.options).Extract(tc.file, []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					ownerID := ""
					fields := map[string]string{}
					for _, node := range result.Nodes {
						if node.Kind == basetypes.KindFunction && node.Name == tc.owner {
							ownerID = node.ID
						}
						if node.Kind == basetypes.KindField && node.Name == tc.field {
							fields[node.TypeName] = node.ID
						}
					}
					if ownerID == "" || fields["Left"] == "" || fields["Right"] == "" || fields["Left"] == fields["Right"] {
						t.Fatalf("missing distinct owner/fields: owner=%q fields=%#v", ownerID, fields)
					}
					for i, receiver := range []string{"Left", "Right"} {
						line := tc.lines[i]
						seen := map[basetypes.EdgeKind]int{}
						for _, edge := range result.Edges {
							if edge.Line != line || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
								continue
							}
							seen[edge.Kind]++
							if edge.From != ownerID || edge.To != fields[receiver] || edge.SourceFile != tc.file || edge.SourceCol != tc.col || edge.Meta[basetypes.MetaReceiverType] != receiver {
								t.Errorf("%s line %d %s fact = %#v", receiver, line, edge.Kind, edge)
							}
						}
						if seen[basetypes.EdgeReads] != 1 || seen[basetypes.EdgeWrites] != 1 {
							t.Errorf("%s line %d facts = %#v, want one read and one write", receiver, line, seen)
						}
					}
				})
			}
		})
	}
}
