package csharp

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestInterfaceInheritanceUsesExtends retains valid interface files without misclassifying implementation.
func TestInterfaceInheritanceUsesExtends(t *testing.T) {
	for _, source := range []string{
		"interface Child : Parent { void Run(); }",
		"interface Child : Parent, Other { void Run(); }",
		"class Outer { public interface Child : Parent { void Run(); } }",
	} {
		t.Run(source, func(t *testing.T) {
			result, err := NewCSharpExtractor().Extract("inheritance.cs", []byte(source), nil)
			require.NoError(t, err)
			var child *basetypes.Node
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindInterface && node.Name == "Child" {
					child = node
				}
			}
			require.NotNil(t, child)
			var targets []string
			for _, edge := range result.Edges {
				if edge.From != child.ID || edge.Kind != basetypes.EdgeExtends && edge.Kind != basetypes.EdgeImplements {
					continue
				}
				require.Equal(t, basetypes.EdgeExtends, edge.Kind)
				target := basetypes.ToNodeFromID(edge.To)
				require.Equal(t, basetypes.KindInterface, target.NodeKind)
				require.False(t, target.IsResolved)
				targets = append(targets, target.Name)
			}
			want := []string{"Parent"}
			if source == "interface Child : Parent, Other { void Run(); }" {
				want = append(want, "Other")
			}
			require.Equal(t, want, targets)
		})
	}
}
