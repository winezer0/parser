package java

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaTypeEnvInfersOnlyDirectConstructors checks inference on authoritative declaration facts.
func TestJavaTypeEnvInfersOnlyDirectConstructors(t *testing.T) {
	const source = "class Use { void run() { var target = factory(new Worker()); var direct = new Worker(); } }"
	result, err := NewJavaExtractor().Extract("Use.java", []byte(source), nil)
	require.NoError(t, err)
	types := map[string]string{}
	for _, binding := range result.LexicalSnapshot.Bindings {
		if binding.Namespace == basetypes.LexicalNamespaceValue {
			types[binding.Name] = binding.TypeName
		}
	}
	require.Equal(t, map[string]string{"target": "", "direct": "Worker"}, types)
}
