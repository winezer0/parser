package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpLambdaFieldAccessDoesNotBelongToOuterMethod checks lambda ownership.
func TestCSharpLambdaFieldAccessDoesNotBelongToOuterMethod(t *testing.T) {
	const source = `using System;
class Box {
    string Name;
    string Run() {
        Func<string> inner = () => this.Name;
        return inner();
    }
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("lambda_owner.cs", []byte(source), nil)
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
			if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 5 {
				t.Fatalf("lambda field read leaked to Run: %#v", edge)
			}
		}
	}
}
