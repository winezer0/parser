package c_lang

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCOffsetPointerOpaqueWriteKeepsStorageIdentity checks bounded pointer-offset propagation.
func TestCOffsetPointerOpaqueWriteKeepsStorageIdentity(t *testing.T) {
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
		t.Run(name, func(t *testing.T) { checkCOffsetPointer(t, strings.Replace(source, "alias + offset", expression, 1)) })
	}
}

// checkCOffsetPointer checks the actual write and isolates earlier and independent reads.
func checkCOffsetPointer(t *testing.T, source string) {
	t.Helper()
	result, err := NewCExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("offset.c", []byte(source), nil)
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
