package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTopLevelCallUsesFileNodeEndpoint(t *testing.T) {
	src := []byte(`<?php
new FuncCall();
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("index.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	fileNode := firstPHPNodeOfKind(result.Nodes, basetypes.KindFile)
	if fileNode == nil {
		t.Fatal("file node not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		fromNode := basetypes.ToNodeFromID(edge.From)
		if edge.From != fileNode.ID || fromNode.NodeKind != basetypes.KindFile {
			t.Fatalf("call edge from = %q, want file node %q", edge.From, fileNode.ID)
		}
		return
	}
	t.Fatal("expected top-level call edge not found")
}

func firstPHPNodeOfKind(nodes []*basetypes.Node, kind basetypes.NodeKind) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind {
			return node
		}
	}
	return nil
}
