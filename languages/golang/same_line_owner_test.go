package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoSameLineFunctionsKeepFieldOwners checks precise AST ownership.
func TestGoSameLineFunctionsKeepFieldOwners(t *testing.T) {
	const source = `package sample
type Alpha struct { Value int }
type Beta struct { Value int }
func first(item Alpha) int { return item.Value }; func second(item Beta) int { return item.Value }
`
	result, err := NewGoExtractor().Extract("same-line-owner.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	if owners["first"] == "" || owners["second"] == "" {
		t.Fatalf("missing function nodes: %v", owners)
	}
	reads := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 4 {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
			reads["Alpha"] = edge.From == owners["first"]
		}
		if edge.Meta[basetypes.MetaReceiverType] == "Beta" {
			reads["Beta"] = edge.From == owners["second"]
		}
	}
	if !reads["Alpha"] || !reads["Beta"] {
		t.Fatalf("same-line Go field owners=%v, want both exact", reads)
	}
}
