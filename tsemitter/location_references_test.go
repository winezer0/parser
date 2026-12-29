package tsemitter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

// TestStoredReferenceRead keeps reference evidence separate from scalar content and global aliases.
func TestStoredReferenceRead(t *testing.T) {
	for _, name := range []string{"exact", "content only", "overwrite", "weak overwrite", "alternatives", "other field", "other owner", "budget"} {
		t.Run(name, func(t *testing.T) {
			parser := sitter.NewParser()
			t.Cleanup(parser.Close)
			require.NoError(t, parser.SetLanguage(golang.GetLanguage()))
			tree, err := parser.ParseCtx(t.Context(), nil, []byte("package sample\nfunc run() {}"))
			require.NoError(t, err)
			t.Cleanup(tree.Close)
			result := &basetypes.ExtractionResult{}
			state := valueflow.New()
			if name == "budget" {
				state, err = valueflow.NewBounded(valueflow.Limits{MaxStates: 32, MaxLocations: 1, MaxValues: 1, MaxPathDepth: 1})
				require.NoError(t, err)
			}
			values := NewLocationValues(NewNodeEmitter(NodeEmitterConfig{FilePath: "reference.go", Language: basetypes.LanguageGo, Result: result}), state)
			access := LocationAccess{Node: tree.RootNode(), OwnerID: "owner", Location: valueflow.Location{OwnerID: "owner", ObjectID: "box", Field: "value"}}
			values.Write(access, []string{"content"}, false)
			if name != "content only" {
				values.BindLocationReference(access, "original")
			}
			switch name {
			case "overwrite", "weak overwrite":
				access.Conditional = name == "weak overwrite"
				values.Write(access, nil, access.Conditional)
				values.BindLocationReference(access, "")
			case "alternatives", "budget":
				access.Conditional = true
				values.BindLocationReference(access, "other")
			case "other field":
				access.Location.Field = "other"
			case "other owner":
				access.OwnerID, access.Location.OwnerID = "foreign", "foreign"
			}
			read := values.Read(access)
			var binding *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaValueBindingTarget] == read {
					binding = node
				}
			}
			if name == "overwrite" || name == "content only" || name == "other field" || name == "other owner" {
				require.Nil(t, binding)
				return
			}
			require.NotNil(t, binding)
			require.Equal(t, read, binding.Meta[basetypes.MetaMemoryLocation])
			require.Equal(t, basetypes.ValueAccessBind, binding.Meta[basetypes.MetaValueAccess])
			require.Equal(t, basetypes.ValueProofCandidate, binding.Meta[basetypes.MetaValueProof])
			want := []string{"original"}
			if name == "alternatives" {
				want = append(want, "other")
			}
			if name == "budget" {
				require.True(t, result.Quality.Truncated)
				require.Len(t, basetypes.ValuePossibleObjects(binding.Meta), 1)
			} else {
				require.ElementsMatch(t, want, basetypes.ValuePossibleObjects(binding.Meta))
			}
			require.Empty(t, state.PossibleObjects("owner", "original"))
			require.Empty(t, state.PossibleObjects("owner", "other"))
		})
	}
}
