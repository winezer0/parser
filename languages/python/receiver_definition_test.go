package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonReceiverDefinitionRebinding clears stale constructor evidence without entering nested bodies.
func TestPythonReceiverDefinitionRebinding(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for name, declaration := range map[string]string{
		"function":        "def service(): pass",
		"class":           "class service: pass",
		"import-function": "def service(): pass",
		"unrelated-body":  "def nested(): service = Other()",
	} {
		for mode, options := range map[string]pipeline.ExtractOptions{
			"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
		} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				source := "def run():\n    service = Service()\n    " + declaration + "\n    service.execute()\n"
				if name == "import-function" {
					source = "import external as service\ndef run():\n    def service(): pass\n    service.execute()\n"
				}
				result, err := NewPythonExtractorWithOptions(options).Extract("rebound.py", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeCalls || edge.Line != 4 || basetypes.ToNodeFromID(edge.To).Name != "execute" {
						continue
					}
					count++
					if name == "import-function" && edge.Meta[basetypes.MetaImportPath] != nil {
						t.Errorf("stale import=%v", edge.Meta)
					}
					want := ""
					if name == "unrelated-body" {
						want = "Service"
					}
					got, _ := edge.Meta[basetypes.MetaReceiverType].(string)
					wantReceiver := want
					if name == "class" {
						wantReceiver = "service"
						if edge.Meta[basetypes.MetaCallReceiverMode] != basetypes.CallReceiverExplicit {
							t.Fatal("class rebinding lost its explicit receiver convention")
						}
					}
					if got != wantReceiver {
						t.Errorf("receiver=%q want=%q", got, wantReceiver)
					}
					if chain, _ := edge.Meta[basetypes.MetaChainType].(string); chain != want {
						t.Errorf("chain=%q want=%q", chain, want)
					}
					if edge.SourceCol != 5 {
						t.Errorf("column=%d want=5", edge.SourceCol)
					}
				}
				if count != 1 {
					t.Fatalf("execute calls=%d want=1", count)
				}
			})
		}
	}
}
