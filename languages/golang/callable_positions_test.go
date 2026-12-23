package golang

import (
	"fmt"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestCallableSourceRanges preserves complete UTF-8 byte ranges and distinct same-line definitions.
func TestCallableSourceRanges(t *testing.T) {
	const source = "package p\n" +
		"  func First() { println(\"中\") }; func Second() {}\n" +
		"type T struct{}\n" +
		"\tfunc (T) Run() {\n" +
		"\t\tfirst := func() { println(\"一\") }; second := func() { println(\"二\") }\n" +
		"\t\tfirst(); second()\n" +
		"\t}\n"
	result, err := NewGoExtractor().Extract("positions.go", []byte(source), nil)
	require.NoError(t, err)
	var spans []string
	for _, node := range result.Nodes {
		if !basetypes.IsCallableNodeKind(node.Kind) {
			continue
		}
		if node.FilePath == "" {
			require.Zero(t, node.StartLine, "external declarations have no local source extent")
			require.Zero(t, node.StartCol)
			require.Zero(t, node.EndLine)
			require.Zero(t, node.EndCol)
			continue
		}
		spans = append(spans, fmt.Sprintf("%s %s %d:%d-%d:%d", node.Kind, node.Name, node.StartLine, node.StartCol, node.EndLine, node.EndCol))
		rebuilt := *node
		rebuilt.InitNodeID()
		require.Equal(t, rebuilt.ID, node.ID, "definition identity must include its actual start column")
	}
	sort.Strings(spans)
	require.Equal(t, []string{
		"closure closure@5 5:12-5:37",
		"closure closure@5 5:49-5:74",
		"function First 2:3-2:34",
		"function Second 2:36-2:52",
		"method Run 4:2-7:3",
	}, spans)
}
