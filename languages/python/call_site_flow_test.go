package python

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonCallSiteFlowIsolation checks same-line and nested calls without merging their value sources.
func TestPythonCallSiteFlowIsolation(t *testing.T) {
	for _, tc := range []struct {
		name, body                  string
		fullArgs, baseArgs, returns []string
	}{
		{"same-line", "    a = transform(x); b = transform(y + 1)", []string{"9:x:transform", "27:y:transform", "27:1:transform"}, []string{"9:x:transform"}, []string{"9:transform:a", "27:transform:b"}},
		{"nested", "    a = outer(inner(x))", []string{"9:inner:outer", "15:x:inner"}, []string{"15:x:inner"}, []string{"9:outer:a"}},
	} {
		fullOnly := pipeline.FullValueFlowOptions()
		fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				source := "def transform(value): return value\ndef run(x, y):\n" + tc.body + "\n"
				result, err := NewPythonExtractorWithOptions(options).Extract("sites.py", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				var args, returns []string
				for _, edge := range result.Edges {
					if edge.Line != 3 {
						continue
					}
					if opaqueResultObligation(t, edge) {
						continue
					}
					fact := fmt.Sprintf("%d:%s:%s", edge.SourceCol, basetypes.ToNodeFromID(edge.From).Name, basetypes.ToNodeFromID(edge.To).Name)
					if edge.Kind == basetypes.EdgeArgOf {
						args = append(args, fact)
						if edge.Meta[basetypes.MetaArgIndex] != 1 {
							t.Errorf("wrong slot: %+v", edge)
						}
					}
					if edge.Kind == basetypes.EdgeReturnsTo {
						returns = append(returns, fact)
					}
				}
				wantArgs := tc.fullArgs
				if mode == "default" {
					wantArgs = tc.baseArgs
				}
				for label, pair := range map[string][2][]string{"args": {args, wantArgs}, "returns": {returns, tc.returns}} {
					got, want := slices.Clone(pair[0]), slices.Clone(pair[1])
					slices.Sort(got)
					slices.Sort(want)
					if strings.Join(got, "|") != strings.Join(want, "|") {
						t.Errorf("%s=%v want=%v", label, got, want)
					}
				}
			})
		}
	}
}
