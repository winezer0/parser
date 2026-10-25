package csharp

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestRecoveredGenericInitializerDoesNotInventArity keeps a generic comma out of overload selection.
func TestRecoveredGenericInitializerDoesNotInventArity(t *testing.T) {
	for _, expression := range []string{
		"Map(42)",
		"Map(new Dictionary<Type, Entry>(snapshot) { [type] = value })",
	} {
		t.Run(expression, func(t *testing.T) {
			source := "class Demo { void Run() { " + expression + "; } void Map(object value) {} void Map(object first, object second) {} }"
			result, err := NewCSharpExtractor().Extract("recovery.cs", []byte(source), nil)
			require.NoError(t, err)
			var calls []*basetypes.Edge
			for _, edge := range result.Edges {
				target := basetypes.ToNodeFromID(edge.To)
				if edge.Kind == basetypes.EdgeCalls && (target.Name == "Map" || target.Method == "Map") {
					calls = append(calls, edge)
				}
			}
			require.Len(t, calls, 1)
			if calls[0].ArgCount != nil {
				require.Equal(t, basetypes.ExactArity(1), *calls[0].ArgCount)
			}
		})
	}
	require.Nil(t, csharpArgumentArity(nil))
}
