package php

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPhpClosureReadsWritesAreOwnedByClosure(t *testing.T) {
	src := []byte(`<?php
class Counter {
    public int $value = 0;
    public function run() {
        $next = function() { $this->value = $this->value + 1; return $this->value; };
        return $next();
    }
}
`)
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("counter.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindClosure {
			closureID = node.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected closure node")
	}
	var reads, writes bool
	for _, edge := range result.Edges {
		if edge == nil || edge.From != closureID {
			continue
		}
		reads = reads || edge.Kind == basetypes.EdgeReads
		writes = writes || edge.Kind == basetypes.EdgeWrites
	}
	if !reads || !writes {
		t.Fatalf("closure reads/writes = %v/%v, want both; closure=%s", reads, writes, closureID)
	}
}

func expectedPHPClosureID(filePath string, startLine, endLine int) string {
	node := &basetypes.Node{
		Kind:      basetypes.KindClosure,
		Name:      basetypes.MakeClosureName(startLine),
		FilePath:  filePath,
		StartLine: startLine,
		EndLine:   endLine,
		Language:  basetypes.LanguagePHP,
		Meta:      map[string]any{basetypes.MetaIsClosure: true},
	}
	return node.InitNodeID()
}

func TestPhpClosureNode(t *testing.T) {
	src := []byte(`<?php
function outer() {
    $fn = function() { return 42; };
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node for anonymous function")
	}
	expectedID := expectedPHPClosureID("test.php", 3, 3)
	if closureNode.ID != expectedID {
		t.Fatalf("closure ID mismatch, want %s got %s", expectedID, closureNode.ID)
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
}

func TestPhpClosureMemberOf(t *testing.T) {
	src := []byte(`<?php
function runner() {
    $fn = function() { return 1; };
    return $fn();
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(e.To, "runner") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to runner")
	}
}

func TestPhpArrowFunctionNode(t *testing.T) {
	src := []byte(`<?php
function outer() {
    $fn = fn() => 42;
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node for arrow function")
	}
	expectedID := expectedPHPClosureID("test.php", 3, 3)
	if closureNode.ID != expectedID {
		t.Fatalf("closure ID mismatch, want %s got %s", expectedID, closureNode.ID)
	}
}

func TestPhpClosureMultipleAnonymous(t *testing.T) {
	src := []byte(`<?php
function outer() {
    $a = function() { return 1; };
    $b = fn() => 2;
    return $a() + $b();
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	expectedIDs := map[string]bool{
		expectedPHPClosureID("test.php", 3, 3): false,
		expectedPHPClosureID("test.php", 4, 4): false,
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			if _, ok := expectedIDs[n.ID]; ok {
				expectedIDs[n.ID] = true
			}
		}
	}
	for id, found := range expectedIDs {
		if !found {
			t.Fatalf("expected closure ID %s", id)
		}
	}
}

func TestPhpArrowFunctionCapturesOuterVariable(t *testing.T) {
	src := []byte(`<?php
function outer() {
    $offset = 1;
    $fn = fn($value) => $value + $offset;
}
`)
	result, err := NewPHPExtractor().Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.Meta[basetypes.MetaCapturedVar] == "offset" {
			return
		}
	}
	t.Fatal("expected capture edge for arrow function outer variable $offset")
}

func TestPhpAnonymousFunctionUseCaptures(t *testing.T) {
	src := []byte(`<?php
function outer() {
    $offset = 1;
    $prefix = "value:";
    $fn = function($value) use ($offset, &$prefix) {
        $prefix .= $value + $offset;
        return $prefix;
    };
}
`)
	result, err := NewPHPExtractor().Extract("test.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureID string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindClosure {
			closureID = node.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected anonymous function closure")
	}

	captured := map[string]bool{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCaptures || edge.From != closureID {
			continue
		}
		if name, ok := edge.Meta[basetypes.MetaCapturedVar].(string); ok {
			captured[name] = true
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.NodeKind != basetypes.KindVariable && target.NodeKind != basetypes.KindLocal {
			t.Fatalf("capture target kind = %q, want variable or local", target.NodeKind)
		}
	}
	for _, name := range []string{"offset", "prefix"} {
		if !captured[name] {
			t.Errorf("missing explicit use capture %q; captures=%v", name, captured)
		}
	}
}
