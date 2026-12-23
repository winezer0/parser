package python

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonClosureSourceExtents retains precise ends for sibling and nested callable bodies.
func TestPythonClosureSourceExtents(t *testing.T) {
	const source = "def run():\n    f = lambda: 1; g = lambda: '中'\n    return f(), g()\n"
	extractor := NewPythonExtractor()
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("positions.py", []byte(source), nil)
	require.NoError(t, err)
	var spans []string
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindClosure {
			continue
		}
		spans = append(spans, fmt.Sprintf("%d:%d-%d:%d", node.StartLine, node.StartCol, node.EndLine, node.EndCol))
		clone := *node
		clone.ID = ""
		require.Equal(t, node.ID, clone.InitNodeID())
	}
	sort.Strings(spans)
	require.Equal(t, "2:24-2:37|2:9-2:18", strings.Join(spans, "|"))
}

// TestPythonGeneratorAndNestedFunctionExtents completes every closure form emitted by the shared walker.
func TestPythonGeneratorAndNestedFunctionExtents(t *testing.T) {
	const source = "def run():\n    g = (x for x in [1])\n    def nested():\n        return 1\n    return g, nested\n"
	extractor := NewPythonExtractor()
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("nested.py", []byte(source), nil)
	require.NoError(t, err)
	var spans []string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			spans = append(spans, fmt.Sprintf("%d:%d-%d:%d", node.StartLine, node.StartCol, node.EndLine, node.EndCol))
		}
	}
	sort.Strings(spans)
	require.Equal(t, "2:9-2:25|3:5-4:17", strings.Join(spans, "|"))
}
