package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestAnonymousVariableStructPreservesFieldOwner binds an inline field to its actual declared type.
func TestAnonymousVariableStructPreservesFieldOwner(t *testing.T) {
	const source = "package sample\nimport \"sync\"\nvar helpers struct{ once sync.Once }\nfunc run() { helpers.once.Do(func(){}) }\n"
	result, err := NewGoExtractor().Extract("anonymous.go", []byte(source), nil)
	require.NoError(t, err)
	var variable, owner, field *basetypes.Node
	for _, node := range result.Nodes {
		switch {
		case node.Kind == basetypes.KindVariable && node.Name == "helpers":
			variable = node
		case node.Kind == basetypes.KindType && node.Name == "struct@3:13":
			owner = node
		case node.Kind == basetypes.KindField && node.Name == "once":
			field = node
		}
	}
	require.NotNil(t, variable)
	require.NotNil(t, owner)
	require.NotNil(t, field)
	require.Equal(t, basetypes.DeclarationInline, owner.DeclarationOrigin)
	require.Equal(t, "struct@3:13", field.TypeName)
	require.Equal(t, "sync.Once", field.Meta[basetypes.MetaFieldType])
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeTypedAs && edge.From == variable.ID {
			require.Equal(t, owner.ID, edge.To)
			return
		}
	}
	t.Fatal("missing inline variable type binding")
}
