package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpConditionalAccessResolvesField checks a nullable receiver field read.
func TestCSharpConditionalAccessResolvesField(t *testing.T) {
	const source = `class Profile { public string Name; }
class Service {
    string Read(Profile? profile) { return profile?.Name; }
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("conditional_access.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		owner, field := "", ""
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindMethod && node.Name == "Read" {
				owner = node.ID
			}
			if node.Kind == basetypes.KindField && node.Name == "Name" {
				field = node.ID
			}
		}
		if owner == "" || field == "" {
			t.Fatalf("owner=%q field=%q", owner, field)
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 3 {
				if edge.To != field || edge.Meta[basetypes.MetaReceiverType] != "Profile" {
					t.Fatalf("conditional field read=%#v, want field=%q receiver=Profile", edge, field)
				}
				return
			}
		}
		t.Fatal("missing Profile?.Name read")
	}
}
