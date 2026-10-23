package java

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestReflectionClassLookupRespectsInheritedUncertainty keeps a possible inherited value ahead of Class spelling.
func TestReflectionClassLookupRespectsInheritedUncertainty(t *testing.T) {
	for _, tc := range []struct {
		name, parent string
		dynamic      bool
	}{
		{"plain class", "", true},
		{"unknown inherited members", " implements Unknown", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "class Demo" + tc.parent + " { void load(String name) { Class.forName(name); } }"
			result, err := NewJavaExtractor().Extract("Demo.java", []byte(source), nil)
			require.NoError(t, err)
			var calls []*basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls {
					calls = append(calls, edge)
				}
			}
			require.Len(t, calls, 1)
			require.Equal(t, tc.dynamic, calls[0].Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismTypeLookup))
			require.True(t, basetypes.IsUnresolvedTarget(calls[0].To))
			if !tc.dynamic {
				require.Equal(t, "forName", basetypes.ToNodeFromID(calls[0].To).Name)
				require.Equal(t, basetypes.LexicalUnknown, calls[0].Meta[basetypes.MetaLexicalState])
			}
		})
	}
}
