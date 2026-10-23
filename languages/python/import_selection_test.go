package python

import (
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"testing"
)

// TestPythonRepeatedImportsUsePrecedingBinding checks direct execution rather than definition order.
func TestPythonRepeatedImportsUsePrecedingBinding(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range []struct{ name, source, first, second string }{
		{"module", "import first as api\napi.execute()\nimport second as api\napi.execute()\n", "execute", "execute"},
		{"named", "from first import older as action\naction()\nfrom second import newer as action\naction()\n", "older", "newer"},
	} {
		for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				result, err := NewPythonExtractorWithOptions(options).Extract("imports.py", []byte(tc.source), nil)
				require.NoError(t, err)
				seen := map[int]string{}
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeCalls {
						continue
					}
					target := basetypes.ToNodeFromID(edge.To)
					seen[edge.Line] = target.PkgName + ":" + target.Name
					require.Equal(t, target.PkgName, edge.Meta[basetypes.MetaImportPath])
				}
				require.Equal(t, map[int]string{2: "first:" + tc.first, 4: "second:" + tc.second}, seen)
			})
		}
	}
}

// TestPythonRepeatedModuleImportsStayUnknownInDelayedBodies does not infer invocation order.
func TestPythonRepeatedModuleImportsStayUnknownInDelayedBodies(t *testing.T) {
	for _, tc := range []struct{ name, source, symbol string }{
		{"module", "import first as api\ndef before():\n    api.execute()\nimport second as api\ndef after():\n    api.execute()\n", "api"},
		{"named", "from first import older as action\ndef before():\n    action()\nfrom second import newer as action\ndef after():\n    action()\n", "action"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewPythonExtractor().Extract("imports.py", []byte(tc.source), nil)
			require.NoError(t, err)
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				require.Empty(t, basetypes.ToNodeFromID(edge.To).PkgName)
				require.NotContains(t, edge.Meta, basetypes.MetaImportPath)
				seen[edge.Line] = true
				selected := result.LexicalIndex.Lookup(tc.symbol, basetypes.LexicalPosition{Line: edge.Line, Column: edge.SourceCol})
				require.Equal(t, basetypes.LexicalUnknown, selected.State)
				require.Equal(t, tc.symbol, selected.Binding.Name)
			}
			require.Equal(t, map[int]bool{3: true, 6: true}, seen)
		})
	}
}
