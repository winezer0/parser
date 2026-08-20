package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractMethodBodyCalls(t *testing.T) {
	src := []byte(`<?php
class User {
    public function getName() {
        return $this->format("user");
    }

    private function format($value) {
        return trim($value);
    }
}

function trim($str) {
    return $str;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// The getName method body contains a $this->format("user") call.
	var getNameNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			getNameNode = n
			break
		}
	}
	if getNameNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}

	var foundCall bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeCalls || e.From != getNameNode.ID {
			continue
		}
		toNode := basetypes.ParseToNode(e.To)
		methodName := toNode.Method
		if methodName == "" {
			methodName = toNode.Name
		}
		if methodName == "format" && e.ArgCount != nil && e.ArgCount.Contains(1) {
			foundCall = true
			break
		}
	}
	if !foundCall {
		t.Fatal("expected call edge from 'getName' to 'format' with arg count 1 not found")
	}
}
