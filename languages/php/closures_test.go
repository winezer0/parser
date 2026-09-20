package php

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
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

func expectedPHPClosureID(filePath string, startLine, startCol, endLine int) string {
	argCount := basetypes.ExactArity(0)
	node := &basetypes.Node{
		Kind:      basetypes.KindClosure,
		Name:      langnaming.MakeClosureName(startLine),
		FilePath:  filePath,
		StartLine: startLine,
		StartCol:  startCol,
		EndLine:   endLine,
		Language:  basetypes.LanguagePHP,
		Meta:      map[string]any{basetypes.MetaIsClosure: true},
		ArgCount:  &argCount,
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
	expectedID := expectedPHPClosureID("test.php", 3, 11, 3)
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
	expectedID := expectedPHPClosureID("test.php", 3, 11, 3)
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
		expectedPHPClosureID("test.php", 3, 10, 3): false,
		expectedPHPClosureID("test.php", 4, 10, 4): false,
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

func TestPHPClosuresOnSameLineHaveDistinctIdentity(t *testing.T) {
	result, err := NewPHPExtractor().Extract("same_line.php", []byte(`<?php function run() { $a = fn($x) => $x; $b = fn($x) => $x; }`), nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	owners := map[string]bool{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindClosure {
			ids[node.ID] = true
			if node.StartCol <= 0 {
				t.Fatalf("closure %q has invalid column %d", node.ID, node.StartCol)
			}
		}
	}
	if len(ids) != 2 {
		t.Fatalf("closure IDs=%v, want two distinct same-line closures", ids)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeParamOf && ids[edge.To] {
			owners[edge.To] = true
		}
	}
	if len(owners) != 2 {
		t.Fatalf("parameter owners=%v, want both same-line closures", owners)
	}
}

func TestPHPNestedClosureParameterOwners(t *testing.T) {
	src := []byte(`<?php function run() { $outer = function($a) { return function($b) { return $b; }; }; }`)
	result, err := NewPHPExtractor().Extract("nested.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := make([]*basetypes.Node, 0, 2)
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindClosure {
			closures = append(closures, node)
		}
	}
	if len(closures) != 2 {
		t.Fatalf("closures=%v, want outer and inner closure", closures)
	}
	if closures[0].StartCol > closures[1].StartCol {
		closures[0], closures[1] = closures[1], closures[0]
	}
	assertPHPEdge(t, result, basetypes.EdgeMemberOf, closures[1].ID, closures[0].ID)
	for _, tc := range []struct {
		name  string
		owner string
	}{{"a", closures[0].ID}, {"b", closures[1].ID}} {
		assertPHPEdge(t, result, basetypes.EdgeParamOf, nodeIDByKindAndName(result, basetypes.KindParam, tc.name), tc.owner)
	}
}

func assertPHPEdge(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.EdgeKind, from, to string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == kind && edge.From == from && edge.To == to {
			return
		}
	}
	t.Fatalf("missing %s edge %q -> %q", kind, from, to)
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
	var closureID, parameterID string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
		if node != nil && node.Kind == basetypes.KindParam && node.Name == "value" {
			parameterID = node.ID
		}
	}
	assertPHPEdge(t, result, basetypes.EdgeParamOf, parameterID, closureID)
	if result.Quality.DiagnosticCount(basetypes.DiagnosticBindingLookupFailed) != 0 {
		t.Fatalf("unexpected binding diagnostics: %#v", result.Quality.Diagnostics)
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
