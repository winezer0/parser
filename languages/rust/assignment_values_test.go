package rust

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustAssignmentValues checks reaching definitions without erasing earlier reads or branch alternatives.
func TestRustAssignmentValues(t *testing.T) {
	for _, mode := range []string{"base", "base and full", "full only"} {
		t.Run(mode, func(t *testing.T) {
			options := pipeline.DefaultExtractOptions()
			if mode != "base" {
				options = pipeline.FullValueFlowOptions()
			}
			if mode == "full only" {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			for _, tc := range []struct {
				name, body      string
				versions, read  int
				callReadsBefore bool
			}{
				{"overwrite", "let mut value = input; value = 0; let output = value;", 2, 1, false},
				{"same line writes", "let mut value = input; value = 1; value = 2; let output = value;", 3, 2, false},
				{"earlier read", "let mut value = input; let snapshot = value; value = 0; let output = value;", 2, 1, false},
				{"call reads old value", "let mut value = input; value = identity(value); let output = value;", 2, 1, true},
				{"nested block", "let mut value = input; { value = 0; } let output = value;", 2, 1, false},
				{"shadowed block", "let value = input; { let value = 0; } let output = value;", 2, 0, false},
				{"conditional write", "let mut value = input; if flag { value = 0; } let output = value;", 1, 0, false},
				{"loop write", "let mut value = input; while flag { value = 0; } let output = value;", 1, 0, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					source := "fn identity(item: i32) -> i32 { item }\nfn run(input: i32, flag: bool) { " + tc.body + " }"
					result, err := NewRustExtractorWithOptions(options).Extract("assignments.rs", []byte(source), nil)
					require.NoError(t, err)
					var values []*basetypes.Node
					for _, node := range result.Nodes {
						if node.Kind == basetypes.KindLocal && node.Name == "value" {
							values = append(values, node)
						}
					}
					sort.Slice(values, func(i, j int) bool {
						if values[i].StartLine != values[j].StartLine {
							return values[i].StartLine < values[j].StartLine
						}
						return values[i].StartCol < values[j].StartCol
					})
					require.Len(t, values, tc.versions)
					output := findRustTestNode(result, basetypes.KindLocal, "output")
					require.NotNil(t, output)
					var reads []string
					for _, edge := range result.Edges {
						if edge.Kind == basetypes.EdgeValueFlow && edge.To == output.ID {
							reads = append(reads, edge.From)
						}
					}
					require.Equal(t, []string{values[tc.read].ID}, reads)
					if snapshot := findRustTestNode(result, basetypes.KindLocal, "snapshot"); snapshot != nil {
						var earlier []string
						for _, edge := range result.Edges {
							if edge.Kind == basetypes.EdgeValueFlow && edge.To == snapshot.ID {
								earlier = append(earlier, edge.From)
							}
						}
						require.Equal(t, []string{values[0].ID}, earlier)
					}
					if tc.callReadsBefore {
						var arguments, returns []string
						for _, edge := range result.Edges {
							if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.To).Name == "identity" {
								arguments = append(arguments, edge.From)
							}
							if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(edge.From).Name == "identity" {
								returns = append(returns, edge.To)
							}
						}
						require.Equal(t, []string{values[0].ID}, arguments)
						require.Equal(t, []string{values[1].ID}, returns)
					}
				})
			}
		})
	}
}
