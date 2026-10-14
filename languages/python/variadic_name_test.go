package python

import (
	"fmt"
	"slices"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonVariadicNames preserves user-defined variadic names and their body references.
func TestPythonVariadicNames(t *testing.T) {
	const source = "def collect(*items, **options):\n    sink(items, options)\ndef typed(*items: str, **options: int):\n    sink(items, options)\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("variadic.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var params, args []string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindParam {
					params = append(params, fmt.Sprintf("%s:%v:%v", node.Name, node.Meta[basetypes.MetaPosition], node.Meta[basetypes.MetaVariadic]))
				}
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf {
					args = append(args, fmt.Sprintf("%s:%v", basetypes.ToNodeFromID(edge.From).Name, edge.Meta[basetypes.MetaArgIndex]))
				}
			}
			for label, pair := range map[string][2][]string{"params": {params, {"*items:1:true", "**options:2:true", "*items:1:true", "**options:2:true"}}, "args": {args, {"*items:1", "**options:2", "*items:1", "**options:2"}}} {
				slices.Sort(pair[0])
				slices.Sort(pair[1])
				if !slices.Equal(pair[0], pair[1]) {
					t.Errorf("%s=%v want=%v", label, pair[0], pair[1])
				}
			}
		})
	}
}
