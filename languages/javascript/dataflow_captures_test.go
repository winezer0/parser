package javascript

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestCapturedParameterFlowsIntoClosureWrite(t *testing.T) {
	src := []byte(`function register(replacement) {
  return response => { response.data = replacement; return response; };
}`)
	result, err := NewJavaScriptExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("capture.js", src, nil)
	require.NoError(t, err)
	var source string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "replacement" {
			source = node.ID
		}
	}
	require.NotEmpty(t, source)
	found := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == source {
			if target := result.NodeByID(edge.To); target != nil && target.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessWrite {
				found = true
			}
		}
	}
	require.True(t, found, "captured replacement must reach the closure's actual write")
}

func TestClosureParameterShadowsOuterParameter(t *testing.T) {
	src := []byte(`function register(replacement) {
  return replacement => { const response = {}; response.data = replacement; return response; };
}`)
	result, err := NewJavaScriptExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("shadow.js", src, nil)
	require.NoError(t, err)
	var outer string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "replacement" && node.StartLine == 1 {
			outer = node.ID
		}
	}
	require.NotEmpty(t, outer)
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == outer {
			if target := result.NodeByID(edge.To); target != nil {
				require.NotEqual(t, basetypes.ValueAccessWrite, target.Meta[basetypes.MetaValueAccess], "shadowed outer binding must not reach the closure write")
			}
		}
	}
}
