package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgNameFunction(t *testing.T) {
	src := []byte(`<?php
namespace App\Models;

function hello() { return "world"; }
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "hello" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'hello' not found")
	}
	if funcNode.PkgName != "App\\Models" {
		t.Fatalf("expected PkgName 'App\\Models', got %q", funcNode.PkgName)
	}
	if funcNode.TypeName != "" {
		t.Fatalf("expected TypeName empty for top-level function, got %q", funcNode.TypeName)
	}
	if funcNode.QualName != "App\\Models.hello" {
		t.Fatalf("expected QualName 'App\\Models.hello', got %q", funcNode.QualName)
	}
}

func TestPkgNameMethod(t *testing.T) {
	src := []byte(`<?php
namespace App\Models;

class User {
    function getName() { return "x"; }
}
`)
	extractor := NewPHPExtractor()
	result, err := extractor.Extract("test.php", src)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "getName" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'getName' not found")
	}
	if methodNode.TypeName != "User" {
		t.Fatalf("expected TypeName 'User', got %q", methodNode.TypeName)
	}
	if methodNode.PkgName != "App\\Models" {
		t.Fatalf("expected PkgName 'App\\Models', got %q", methodNode.PkgName)
	}
	if methodNode.QualName != "App\\Models.User.getName" {
		t.Fatalf("expected QualName 'App\\Models.User.getName', got %q", methodNode.QualName)
	}
}
