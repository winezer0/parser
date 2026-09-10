package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgevalidation"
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

func TestPHPFunctionShapeUsesTypeEndpoints(t *testing.T) {
	result, err := NewPHPExtractor().Extract("typed.php", []byte("<?php\nfunction convert(string $value): Result { return new Result(); }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[basetypes.EdgeKind]bool{
		basetypes.EdgeTypedAs: false,
		basetypes.EdgeReturns: false,
	}
	for _, edge := range result.Edges {
		if _, ok := want[edge.Kind]; !ok {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.NodeKind != basetypes.KindType {
			t.Fatalf("%s target kind = %q, want %q", edge.Kind, target.NodeKind, basetypes.KindType)
		}
		want[edge.Kind] = true
	}
	for kind, found := range want {
		if !found {
			t.Fatalf("missing %s edge", kind)
		}
	}
	if err := edgevalidation.ValidateAll(result.Edges); err != nil {
		t.Fatal(err)
	}
}

func TestPHPCompositeTypesDoNotCollapseMembers(t *testing.T) {
	src := []byte(`<?php
function convert(?User $user, User|Admin $mixed): User|Admin { return $user; }
`)
	result, err := NewPHPExtractor().Extract("composite.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	foundNullable := false
	for _, edge := range result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns) {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From)
		if edge.Kind == basetypes.EdgeReturns || from.Name == "mixed" {
			t.Fatalf("composite PHP type emitted declaration edge: %#v", edge)
		}
		if from.Name == "user" {
			target := basetypes.ToNodeFromID(edge.To)
			if target.Name != "User" || edge.Meta[basetypes.MetaTypeModifier] != "nullable" {
				t.Fatalf("nullable PHP type edge = %#v target=%#v", edge, target)
			}
			foundNullable = true
		}
	}
	if !foundNullable {
		t.Fatal("nullable named PHP type edge not found")
	}
	refs := map[string]bool{}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReferences && edge.Meta[basetypes.MetaRefContext] == basetypes.RefContextType {
			refs[basetypes.ToNodeFromID(edge.To).Name] = true
		}
	}
	if !refs["User"] || !refs["Admin"] {
		t.Fatalf("composite PHP references = %#v", refs)
	}
}

func TestPHPASTTypeOverridesPHPDoc(t *testing.T) {
	src := []byte(`<?php
/**
 * @param int $value
 * @return int
 */
function convert(string $value): string { return $value; }
`)
	result, err := NewPHPExtractor().Extract("precedence.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns) {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "int" {
			t.Fatalf("PHPDoc overrode explicit AST type: %#v", edge)
		}
		if edge.Meta[basetypes.MetaTypeEvidence] != string(basetypes.TypeEvidenceDeclared) {
			t.Fatalf("AST type evidence = %#v", edge.Meta)
		}
	}
}

func TestPHPCompositeASTTypeOverridesPHPDoc(t *testing.T) {
	src := []byte(`<?php
/** @param Legacy $value @return Legacy */
function convert(User|Admin $value): User|Admin { return $value; }
`)
	result, err := NewPHPExtractor().Extract("precedence_composite.php", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	refs := map[string]bool{}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReferences {
			refs[basetypes.ToNodeFromID(edge.To).Name] = true
		}
	}
	if refs["Legacy"] || !refs["User"] || !refs["Admin"] {
		t.Fatalf("composite precedence references = %#v", refs)
	}
}

func firstPHPNodeOfKind(nodes []*basetypes.Node, kind basetypes.NodeKind) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == kind {
			return node
		}
	}
	return nil
}
