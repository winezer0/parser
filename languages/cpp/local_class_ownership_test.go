package cpp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestLocalClassMethodOwnsItsLocals rejects enclosing-function flow ownership inside local methods.
func TestLocalClassMethodOwnsItsLocals(t *testing.T) {
	const source = `int main() { struct Helper { static int run(int input) { int output = input; return output; } }; return Helper::run(1); }`
	result, err := NewCppExtractor().Extract("local.cpp", []byte(source), nil)
	require.NoError(t, err)
	if result.Tree != nil {
		t.Cleanup(result.Tree.Close)
	}
	var local, method string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "output" {
			local = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			method = node.ID
		}
	}
	require.NotEmpty(t, local)
	require.NotEmpty(t, method)
	var owners []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == local {
			owners = append(owners, edge.To)
		}
	}
	require.Equal(t, []string{method}, owners)
}
