package python

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonLiteralCallArguments preserves proven positional types without trusting annotations or expansions.
func TestPythonLiteralCallArguments(t *testing.T) {
	const source = `import os.path
def run(args, kwargs, annotated: str):
    os.path.join("a", 'b')
    os.path.join(b"a", B'b')
    os.path.join(*("a", "b"))
    os.path.join("a", *["b", "c"])
    os.path.join(*args)
    os.path.join(annotated)
    os.path.join(a="a", **kwargs)
    os.path.join("a", b"b")
    os.path.join("a", # literal argument comment
                 "b")
    os.path.join(a="a" # named argument comment
                 )
    os.path.join(b"root", *args, "after")
    os.path.join(*args, b"after")
`
	result, err := NewPythonExtractor().Extract("arguments.py", []byte(source), nil)
	require.NoError(t, err)
	want := map[int][]string{3: {"builtins.str", "builtins.str"}, 4: {"builtins.bytes", "builtins.bytes"}, 5: {"builtins.str", "builtins.str"}, 6: {"builtins.str", "builtins.str", "builtins.str"}, 7: nil, 8: {""}, 9: nil, 10: {"builtins.str", "builtins.bytes"}, 11: {"builtins.str", "builtins.str"}, 13: nil}
	want[15], want[16] = []string{"builtins.bytes"}, nil
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "join" {
			continue
		}
		types, exists := want[edge.Line]
		require.True(t, exists)
		if types == nil {
			require.Empty(t, edge.Meta[basetypes.MetaArgTypes])
		} else {
			require.Equal(t, types, edge.Meta[basetypes.MetaArgTypes])
		}
		if edge.Line == 5 || edge.Line == 6 {
			require.Equal(t, basetypes.ArityPtr(basetypes.ExactArity(len(types))), edge.ArgCount)
		}
		if edge.Line == 7 || edge.Line == 9 {
			require.Nil(t, edge.ArgCount)
		}
		if edge.Line == 11 {
			require.Equal(t, basetypes.ArityPtr(basetypes.ExactArity(2)), edge.ArgCount)
		}
		if edge.Line == 13 {
			require.Equal(t, basetypes.ArityPtr(basetypes.ExactArity(1)), edge.ArgCount)
		}
		delete(want, edge.Line)
	}
	require.Empty(t, want)
}
