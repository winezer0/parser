package rust

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustArrayLocationEvidence covers indexed, borrowed and copied arrays in both flow modes.
func TestRustArrayLocationEvidence(t *testing.T) {
	source, err := os.ReadFile("../../../vulndemo/others/full-value-flow/rust/flow.rs")
	require.NoError(t, err)
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewRustExtractorWithOptions(options).Extract("flow.rs", source, nil)
			require.NoError(t, err)
			owners := make(map[string]string)
			byID := make(map[string]*basetypes.Node)
			for _, node := range result.Nodes {
				byID[node.ID] = node
				if node.Kind == basetypes.KindFunction {
					owners[node.Name] = node.ID
				}
			}
			for _, tc := range []struct{ name, index string }{
				{"array_same", "0"}, {"array_distinct", "1"}, {"array_alias", "0"}, {"array_overwrite", "0"},
				{"array_initializer", "0"}, {"array_initializer_distinct", "1"}, {"array_copy", "0"}, {"array_copy_isolation", "0"},
				{"array_repeat", "1"}, {"array_unknown_write", "0"}, {"array_unknown_read", ""},
				{"initializer_call", "0"}, {"initializer_call_isolation", "0"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					require.NotEmpty(t, owners[tc.name])
					var reads []*basetypes.Node
					for _, node := range result.Nodes {
						if node.Meta[basetypes.MetaCallerCallable] == owners[tc.name] && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
							reads = append(reads, node)
						}
					}
					require.Len(t, reads, 1)
					read := reads[0]
					require.NotEmpty(t, read.Meta[basetypes.MetaMemoryLocation])
					require.Positive(t, read.StartLine)
					require.Positive(t, read.StartCol)
					require.NotContains(t, read.Meta, basetypes.MetaFieldPath)
					if tc.index == "" {
						require.Equal(t, "", read.Meta[basetypes.MetaContainerKey])
						require.Equal(t, basetypes.ValueKeyUnknown, read.Meta[basetypes.MetaContainerKeyState])
					} else {
						require.Equal(t, (basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: tc.index}).Identity(), read.Meta[basetypes.MetaContainerKey])
					}
				})
			}
			for _, name := range []string{"initializer_call", "initializer_call_isolation"} {
				found := false
				for _, edge := range result.Edges {
					value := byID[edge.To]
					if edge.Kind == basetypes.EdgeReturnsTo && value != nil && value.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessWrite && value.Meta[basetypes.MetaCallerCallable] == owners[name] {
						require.Equal(t, true, edge.Meta[basetypes.MetaReturnsToCall])
						require.Positive(t, edge.SourceCol)
						found = true
					}
				}
				require.True(t, found, "%s must retain an actual call-return binding", name)
			}
		})
	}
}
