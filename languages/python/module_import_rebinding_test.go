package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonModuleImportRebinding rejects stale imports while preserving a subsequent import.
func TestPythonModuleImportRebinding(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for name, binding := range map[string]string{
		"assignment":    "service = factory()",
		"function":      "def service(): pass",
		"class":         "class service: pass",
		"restored":      "service = factory(); import external as service",
		"untouched":     "other = factory()",
		"nested-import": "service = factory();\ndef nested():\n    import external as service",
	} {
		for mode, options := range map[string]pipeline.ExtractOptions{
			"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
		} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				source := "import external as service\n" + binding + "\ndef run():\n    service.execute()\n"
				result, err := NewPythonExtractorWithOptions(options).Extract("module.py", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeCalls || edge.Line != 4+strings.Count(binding, "\n") || basetypes.ToNodeFromID(edge.To).Name != "execute" {
						continue
					}
					count++
					want := ""
					if name == "restored" || name == "untouched" {
						want = "external"
					}
					got, _ := edge.Meta[basetypes.MetaImportPath].(string)
					if got != want {
						t.Errorf("import=%q want=%q", got, want)
					}
				}
				if count != 1 {
					t.Fatalf("calls=%d want=1", count)
				}
			})
		}
	}
}
