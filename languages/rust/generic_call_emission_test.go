package rust

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestGenericCallEmissionPreservesShape checks turbofish calls independently of project truth.
func TestGenericCallEmissionPreservesShape(t *testing.T) {
	for _, test := range []struct {
		name, expression, target string
	}{
		{"method", "self.touch::<u8>(1)", "touch"},
		{"associated", "Service::make::<u8>(1)", "make"},
		{"function", "build::<u8>(1)", "build"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "struct Service; impl Service { fn run(&self) { " + test.expression + "; } }"
			result, err := NewRustExtractor().Extract("generic.rs", []byte(source), nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Close)
			}
			var calls []*basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls {
					calls = append(calls, edge)
				}
			}
			require.Len(t, calls, 1)
			target := result.EdgeTargetIdentity(calls[0])
			name := target.Name
			if target.Method != "" {
				name = target.Method
			}
			require.Equal(t, test.target, name)
			require.Equal(t, "generic.rs", calls[0].SourceFile)
			require.Equal(t, 1, calls[0].Line)
			require.Equal(t, 48, calls[0].SourceCol)
			require.NotNil(t, calls[0].ArgCount)
			want := 1
			if test.name == "method" {
				require.Equal(t, basetypes.CallReceiverBound, calls[0].Meta[basetypes.MetaCallReceiverMode])
			}
			require.Equal(t, want, calls[0].ArgCount.Min)
		})
	}
}

// TestRustCallFunctionNil rejects absent callable syntax.
func TestRustCallFunctionNil(t *testing.T) {
	require.Nil(t, rustCallFunction(nil))
}
