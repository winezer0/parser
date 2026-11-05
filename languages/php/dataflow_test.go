package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPhpDataflow_LocalVarValueFlow(t *testing.T) {
	src := []byte(`<?php
function run() {
    $x = 42;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'x' not found")
	}
	var valueFlow bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			valueFlow = true
			break
		}
	}
	if !valueFlow {
		t.Fatal("expected EdgeValueFlow from literal to local x")
	}
}

// TestPhpDataflow_AssignmentVersions separates sequential scalar definitions.
func TestPhpDataflow_AssignmentVersions(t *testing.T) {
	result, err := NewPHPExtractor().Extract("test.php", []byte("<?php\nfunction run() {\n $x = 1;\n $x = 42;\n}\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for line, want := range map[int]string{3: "1", 4: "42"} {
		var target string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindLocal && node.Name == "x" && node.StartLine == line {
				target = node.ID
			}
		}
		if target == "" {
			t.Fatalf("missing write version at line %d", line)
		}
		var sources []string
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.To == target {
				sources = append(sources, basetypes.ToNodeFromID(edge.From).Name)
			}
		}
		if len(sources) != 1 || sources[0] != want {
			t.Fatalf("line %d: got %v want %s", line, sources, want)
		}
	}
}

func TestPhpDataflow_CallArgEdge(t *testing.T) {
	src := []byte(`<?php
function add($a, $b) {
    return $a + $b;
}
function run() {
    $result = add(10, 20);
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var argEdge0, argEdge1 bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeArgOf {
			idx, _ := e.Meta[basetypes.MetaArgIndex].(int)
			if idx == 1 {
				argEdge0 = true
			}
			if idx == 2 {
				argEdge1 = true
			}
		}
	}
	if !argEdge0 {
		t.Fatal("expected EdgeArgOf with arg_index=1 for literal 10")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=2 for literal 20")
	}
}

func TestPhpDataflow_ReturnStatementProducesValueFlow(t *testing.T) {
	src := []byte(`<?php
function identity($v) {
    return $v;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var returnsTo bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow {
			returnsTo = true
			break
		}
	}
	if !returnsTo {
		t.Fatal("expected EdgeValueFlow from return value to identity")
	}
}

func TestPhpDataflow_FlowFromParamToLocal(t *testing.T) {
	src := []byte(`<?php
function run($input) {
    $x = $input;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'x' not found")
	}
	var fromParam bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			for _, n := range result.Nodes {
				if n.ID == e.From && n.Kind == basetypes.KindParam {
					fromParam = true
				}
			}
		}
	}
	if !fromParam {
		t.Fatal("expected EdgeValueFlow from param 'input' to local x")
	}
}

func TestPhpDataflow_CallReturnsToLocal(t *testing.T) {
	src := []byte(`<?php
function greet() {
    return "hello";
}
function run() {
    $msg = greet();
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "msg" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'msg' not found")
	}
	var returnsTo bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturnsTo && e.To == localNode.ID {
			returnsTo = true
			break
		}
	}
	if !returnsTo {
		t.Fatal("expected EdgeReturnsTo from greet() to local msg")
	}
}
