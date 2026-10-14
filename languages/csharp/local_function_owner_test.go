package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpLocalFunctionFieldAccessDoesNotBelongToOuterMethod checks local function ownership.
func TestCSharpLocalFunctionFieldAccessDoesNotBelongToOuterMethod(t *testing.T) {
	const source = `class Box {
    string Name;
    string Run() {
        string Inner() { return this.Name; }
        return Inner();
    }
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("local_function.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		owner := ""
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindMethod && node.Name == "Run" {
				owner = node.ID
				break
			}
		}
		if owner == "" {
			t.Fatal("missing Run method")
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 4 {
				t.Fatalf("local function field read leaked to Run: %#v", edge)
			}
		}
	}
}
