package c_lang

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestVoidPointerParametersCountAsArguments preserves named and unnamed pointer parameters.
func TestVoidPointerParametersCountAsArguments(t *testing.T) {
	for _, source := range []string{
		"int start(int thread, int callback, void *argument);",
		"int start(int, int, void *);",
		"int start(int thread, int callback, void *argument) { return 0; }",
	} {
		t.Run(source, func(t *testing.T) {
			result, err := NewCExtractor().Extract("arity.c", []byte(source), nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Close)
			}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "start" {
					require.NotNil(t, node.ArgCount)
					require.Equal(t, "3", node.ArgCount.String())
					return
				}
			}
			t.Fatal("start declaration missing")
		})
	}
}
