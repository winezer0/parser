package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoEmbeddedGenericTypeKeepsOuterTarget checks a dotted type argument.
func TestGoEmbeddedGenericTypeKeepsOuterTarget(t *testing.T) {
	const source = `package sample
import pkg "example.com/pkg"
type Box[T any] struct { Value T }
type Holder struct { Box[pkg.Type] }
`
	result, err := NewGoExtractor().Extract("generic_embed.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var holderID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Holder" {
			holderID = node.ID
		}
	}
	if holderID == "" {
		t.Fatal("missing Holder type")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeComposes || edge.From != holderID {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "Box" {
			t.Fatalf("embedded target=%q, want Box", target.Name)
		}
		return
	}
	t.Fatal("missing embedded composition")
}
