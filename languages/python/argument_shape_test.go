package python

import (
	"fmt"
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonUnknownArgumentSlots rejects positional guesses for named or unpacked arguments.
func TestPythonUnknownArgumentSlots(t *testing.T) {
	const source = "def sink(first, second): pass\ndef run(x, y, args, kwargs):\n    sink(second=x, first=y)\n    sink(*args, y)\n    sink(x, **kwargs)\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("arguments.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf {
					if edge.SourceCol != 5 {
						t.Errorf("wrong call position: %+v", edge)
					}
					got = append(got, fmt.Sprintf("%d:%s:%v", edge.Line, basetypes.ToNodeFromID(edge.From).Name, edge.Meta[basetypes.MetaArgIndex]))
				}
			}
			want := []string{"3:x:0", "3:y:0", "4:args:0", "4:y:0", "5:x:1", "5:kwargs:0"}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("arguments=%v want=%v", got, want)
			}
		})
	}
}
