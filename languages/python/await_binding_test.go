package python

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonAwaitStoredCallSites anchors multiline stored and returned values at their actual call.
func TestPythonAwaitStoredCallSites(t *testing.T) {
	const source = "class Box: pass\nasync def identity(value): return value\nasync def run(input):\n    holder = Box()\n    holder.value = await (\n        identity(input)\n    )\n    return await (\n        identity(holder.value)\n    )\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("await_sites.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var sites []string
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReturnsTo || !strings.Contains(basetypes.ToNodeFromID(edge.From).Name, "identity") {
					continue
				}
				if edge.Meta[basetypes.MetaReturnsToCall] != true || edge.SourceFile != "await_sites.py" {
					t.Errorf("missing call context: %+v", edge)
				}
				sites = append(sites, fmt.Sprintf("%d:%d:%s", edge.Line, edge.SourceCol, basetypes.ToNodeFromID(edge.To).Name))
			}
			slices.Sort(sites)
			if got, want := strings.Join(sites, "|"), "6:9:$access_value|9:9:run"; got != want {
				t.Errorf("sites=%s want=%s", got, want)
			}
		})
	}
}
