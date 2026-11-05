package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonRepeatedCallEndpoints checks one call site across structural and dataflow facts.
func TestPythonRepeatedCallEndpoints(t *testing.T) {
	const source = "if flag:\n    def choose(value): return value\nelse:\n    def choose(value, extra=None): return value\ndef run(item):\n    output = choose(item)\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("repeated_call.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var call *basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 {
					if call != nil {
						t.Fatal("duplicate calls")
					}
					call = edge
				}
			}
			if call == nil {
				t.Fatal("missing call")
			}
			args, returns := 0, 0
			for _, edge := range result.Edges {
				if edge.Line != 6 {
					continue
				}
				if opaqueResultObligation(t, edge) {
					continue
				}
				switch edge.Kind {
				case basetypes.EdgeArgOf:
					args++
					if edge.To != call.To || edge.Meta[basetypes.MetaCallerCallable] != call.From || edge.Meta[basetypes.MetaArgIndex] != 1 || edge.SourceCol != 14 {
						t.Errorf("argument mismatch: %+v call=%+v", edge, call)
					}
				case basetypes.EdgeReturnsTo:
					returns++
					if edge.From != call.To || basetypes.ToNodeFromID(edge.To).Name != "output" || edge.SourceCol != 14 {
						t.Errorf("return mismatch: %+v call=%+v", edge, call)
					}
				}
			}
			if args != 1 || returns != 1 {
				t.Errorf("args=%d returns=%d", args, returns)
			}
		})
	}
}
