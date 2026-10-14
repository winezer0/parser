package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonRepeatedImportsUsePrecedingBinding checks module and named import replacement.
func TestPythonRepeatedImportsUsePrecedingBinding(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for name, source := range map[string]string{
		"module": "import first as api\ndef before():\n    api.execute()\nimport second as api\ndef after():\n    api.execute()\n",
		"named":  "from first import older as action\ndef before():\n    action()\nfrom second import newer as action\ndef after():\n    action()\n",
	} {
		for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				result, err := NewPythonExtractorWithOptions(options).Extract("imports.py", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				seen := map[int]int{}
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeCalls {
						continue
					}
					seen[edge.Line]++
					want, symbol := "first", "execute"
					if edge.Line == 6 {
						want = "second"
					}
					if name == "named" {
						symbol = "older"
						if edge.Line == 6 {
							symbol = "newer"
						}
					}
					target := basetypes.ToNodeFromID(edge.To)
					if edge.Meta[basetypes.MetaImportPath] != want || target.PkgName != want || target.Name != symbol {
						t.Errorf("line=%d target=%+v meta=%v", edge.Line, target, edge.Meta)
					}
				}
				for _, line := range []int{3, 6} {
					if seen[line] != 1 {
						t.Errorf("line=%d count=%d", line, seen[line])
					}
				}
			})
		}
	}
}
