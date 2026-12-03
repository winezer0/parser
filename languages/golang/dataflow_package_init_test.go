package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestGoPackageInitializerIIFEConnectsVariableArgumentsAndResults(t *testing.T) {
	const source = `package sample
func sink(string) string { return "" }
var seed = "input"
var output = func(value string) string { return sink(value) }(seed)
`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("package-init.go", []byte(source), nil)
			require.NoError(t, err)
			var seed, output, closure *basetypes.Node
			for _, node := range result.Nodes {
				switch {
				case node.Kind == basetypes.KindVariable && node.Name == "seed":
					seed = node
				case node.Kind == basetypes.KindVariable && node.Name == "output":
					output = node
				case node.Kind == basetypes.KindClosure:
					closure = node
				}
			}
			require.NotNil(t, seed)
			require.NotNil(t, output)
			require.NotNil(t, closure)
			var argument, returned bool
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.From == seed.ID && edge.To == closure.ID {
					argument = true
				}
				if edge.Kind == basetypes.EdgeReturnsTo && edge.From == closure.ID && edge.To == output.ID {
					returned = true
				}
			}
			require.True(t, argument, "package variable argument should target the invoked closure")
			require.True(t, returned, "IIFE result should bind to the canonical package Variable")
		})
	}
}
