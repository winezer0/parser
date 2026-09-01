package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoTopLevelReferencesUseFileNodeEndpoint(t *testing.T) {
	src := []byte(`package main

type Parent struct{}
type Widget struct{}

type Child struct {
	Parent
	Value Widget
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
		if got := edge.Meta[basetypes.MetaRefContext]; got != basetypes.RefContextType {
			t.Fatalf("reference context = %v, want %q", got, basetypes.RefContextType)
		}
		return
	}
	t.Fatal("reference edge not found")
}

func TestGoExplicitDeclarationTypesUseTypedAs(t *testing.T) {
	src := []byte(`package main

type Widget struct{}

var item Widget
const limit int = 3
`)
	result, err := NewGoExtractor().Extract("decls.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var itemNode, limitNode *basetypes.Node
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		switch node.Name {
		case "item":
			itemNode = node
		case "limit":
			limitNode = node
		}
	}
	if itemNode == nil || limitNode == nil {
		t.Fatal("expected explicit variable and constant nodes")
	}
	assertTypedAsTarget := func(fromID, targetName string) {
		t.Helper()
		for _, edge := range result.Edges {
			if edge.From != fromID || edge.Kind != basetypes.EdgeTypedAs {
				continue
			}
			if target := basetypes.ParseToNode(edge.To); target.Name == targetName {
				return
			}
		}
		t.Fatalf("expected typed_as edge from %q to %q", fromID, targetName)
	}
	assertTypedAsTarget(itemNode.ID, "Widget")
	assertTypedAsTarget(limitNode.ID, "int")
}

func TestGoNamedStructFieldsUseTypedAs(t *testing.T) {
	src := []byte(`package main

type Widget struct{}
type Holder struct {
	Value Widget
}
`)
	result, err := NewGoExtractor().Extract("fields.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldNode *basetypes.Node
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindField && node.Name == "Value" {
			fieldNode = node
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected named field node")
	}
	for _, edge := range result.Edges {
		if edge.From != fieldNode.ID || edge.Kind != basetypes.EdgeTypedAs {
			continue
		}
		if basetypes.ParseToNode(edge.To).Name == "Widget" {
			return
		}
	}
	t.Fatalf("expected typed_as edge from %q to Widget", fieldNode.ID)
}

func firstGoNodeOfKind(nodes []*basetypes.Node, kind basetypes.NodeKind) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind {
			return node
		}
	}
	return nil
}
