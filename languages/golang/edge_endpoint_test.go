package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoTopLevelReferencesUseFileNodeEndpoint(t *testing.T) {
	src := []byte(`package main

type Parent struct{}

type Child struct {
	Parent
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("types.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fileNode := firstGoNodeOfKind(result.Nodes, basetypes.KindFile)
	if fileNode == nil {
		t.Fatal("file node not found")
	}
	for _, edge := range edgesOfKind(result.Edges, basetypes.EdgeReferences) {
		fromNode := basetypes.ParseToNode(edge.From)
		if edge.From != fileNode.ID || fromNode.NodeKind != basetypes.KindFile {
			t.Fatalf("reference edge from = %q, want file node %q", edge.From, fileNode.ID)
		}
		return
	}
	t.Fatal("reference edge not found")
}

func firstGoNodeOfKind(nodes []*basetypes.Node, kind basetypes.NodeKind) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind {
			return node
		}
	}
	return nil
}
