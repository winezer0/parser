package pipeline

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/typescript"
)

// TestContentProjectionSyntax keeps element paths distinct and rejects incomplete or unbounded collections.
func TestContentProjectionSyntax(t *testing.T) {
	syntax := SourceBindingSyntax{Projections: &SourceProjectionSyntax{Values: []string{"array"}, Targets: []string{"array_pattern"}, Leaves: []string{"identifier"}, Excluded: []string{"spread_element", "rest_pattern"}, Separator: ","}}
	for _, test := range []struct {
		name, expression string
		texts            []string
		paths            [][]int
	}{
		{"nested", "[first, [second, third]]", []string{"first", "second", "third"}, [][]int{{0}, {1, 0}, {1, 1}}},
		{"trailing separator", "[first, second,]", []string{"first", "second"}, [][]int{{0}, {1}}},
		{"omitted slot", "[first,,second]", nil, nil},
		{"unknown spread", "[first,...other]", nil, nil},
		{"bounded size", "[" + strings.Repeat("value,", 65) + "]", nil, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := []byte("const result = " + test.expression + ";")
			tree, err := prequery.ParseFile(source, typescript.GetLanguage())
			require.NoError(t, err)
			defer tree.Close()
			require.NoError(t, tree.WithRootNode(func(root *tsitter.Node) error {
				array := firstBindingGrammarNode(root, "array")
				require.NotNil(t, array)
				bindings := projectedValueBindings(array, source, syntax, nil, 2)
				if test.texts == nil {
					require.Empty(t, bindings)
					return nil
				}
				var texts []string
				var paths [][]int
				for _, binding := range bindings {
					require.Equal(t, 2, binding.ReturnPosition)
					texts = append(texts, binding.Expression.Text)
					paths = append(paths, binding.ValuePath)
				}
				require.Equal(t, test.texts, texts)
				require.Equal(t, test.paths, paths)
				_, complete := projectionLeaves(array, syntax, nil, false, make([]int, 9))
				require.False(t, complete)
				return nil
			}))
		})
	}
}
