package cpp

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppOffsetPointerOpaqueWriteKeepsStorageIdentity checks bounded pointer-offset propagation.
func TestCppOffsetPointerOpaqueWriteKeepsStorageIdentity(t *testing.T) {
	source := `void update(char *out, char input);
void run(char input, int offset) {
    char buffer[8] = {0};
    char other[8] = {0};
    char *alias = buffer;
    const char *before = buffer;
    update(alias + offset, input);
    const char *after = buffer;
    const char *unrelated = other;
}`
	for name, expression := range map[string]string{"add": "alias + offset", "commuted": "offset + alias", "subtract": "alias - offset", "address": "&*(alias + offset)"} {
		t.Run(name, func(t *testing.T) { checkCppOffsetPointer(t, strings.Replace(source, "alias + offset", expression, 1)) })
	}
}

// checkCppOffsetPointer checks the actual write and isolates earlier and independent reads.
func checkCppOffsetPointer(t *testing.T, source string) {
	t.Helper()
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("offset.cpp", []byte(source), nil)
	require.NoError(t, err)
	var write *basetypes.Node
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 7 {
			write = node
		}
	}
	require.NotNil(t, write)
	var after, leaked bool
	for _, edge := range result.Edges {
		after = after || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && edge.Line == 8
		leaked = leaked || edge.Kind == basetypes.EdgeValueFlow && edge.From == write.ID && (edge.Line == 6 || edge.Line == 9)
	}
	require.True(t, after)
	require.False(t, leaked)
}
