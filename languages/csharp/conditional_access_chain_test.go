package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpConditionalAccessChainResolvesNestedField checks nullable receiver chains.
func TestCSharpConditionalAccessChainResolvesNestedField(t *testing.T) {
	const source = `class Address { public string City; }
class Profile { public Address Address; }
class Service {
    string Read(Profile? profile) { return profile?.Address.City; }
}`
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("conditional_chain.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		owner, address, city := "", "", ""
		for _, node := range result.Nodes {
			switch {
			case node.Kind == basetypes.KindMethod && node.Name == "Read":
				owner = node.ID
			case node.Kind == basetypes.KindField && node.Name == "Address":
				address = node.ID
			case node.Kind == basetypes.KindField && node.Name == "City":
				city = node.ID
			}
		}
		if owner == "" || address == "" || city == "" {
			t.Fatalf("owner=%q address=%q city=%q", owner, address, city)
		}
		seen := map[string]bool{}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 4 {
				seen[edge.To] = true
			}
		}
		if !seen[address] || !seen[city] || len(seen) != 2 {
			t.Fatalf("conditional chain reads=%v, want Address and City", seen)
		}
	}
}
