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
		toNode := basetypes.ToNodeFromID(e.To)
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

func TestExtractBuiltinCallInNullCoalesceReturn(t *testing.T) {
	src := []byte(`<?php
class VulnParent
{
    public function exec(string $cmd): string
    {
        return shell_exec($cmd) ?? '';
    }
}
`)
	result, err := NewPHPExtractor().Extract("common/VulnParent.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var execID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "exec" {
			execID = node.ID
			break
		}
	}
	if execID == "" {
		t.Fatal("expected VulnParent::exec method")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.From != execID {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "shell_exec" {
			return
		}
	}
	t.Fatal("expected VulnParent::exec to call shell_exec")
}
