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
	result, err := extractor.Extract("test.php", src, nil)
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
	if funcNode.QualName != "app\\models\\hello" {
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
	result, err := extractor.Extract("test.php", src, nil)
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
	if methodNode.TypeName != "app\\models\\user" {
		t.Fatalf("expected TypeName 'User', got %q", methodNode.TypeName)
	}
	if methodNode.PkgName != "App\\Models" {
		t.Fatalf("expected PkgName 'App\\Models', got %q", methodNode.PkgName)
	}
	if methodNode.QualName != "app\\models\\user.getname" {
		t.Fatalf("expected QualName 'App\\Models.User.getName', got %q", methodNode.QualName)
	}
}

// TestPkgNameClassInterfaceField verifies PkgName, TypeName, and QualName for class/interface/field nodes.
func TestPkgNameClassInterfaceField(t *testing.T) {
	tests := []struct {
		name         string
		src          []byte
		wantKind     basetypes.NodeKind
		wantName     string
		wantPkgName  string
		wantTypeName string
		wantQualName string
	}{
		{
			name:         "class",
			src:          []byte("<?php\nnamespace App\\Models;\n\nclass User {}\n"),
			wantKind:     basetypes.KindType,
			wantName:     "User",
			wantPkgName:  "App\\Models",
			wantTypeName: "",
			wantQualName: "app\\models\\user",
		},
		{
			name:         "interface",
			src:          []byte("<?php\nnamespace App\\Models;\n\ninterface Reader {}\n"),
			wantKind:     basetypes.KindInterface,
			wantName:     "Reader",
			wantPkgName:  "App\\Models",
			wantTypeName: "",
			wantQualName: "app\\models\\reader",
		},
		{
			name:         "field",
			src:          []byte("<?php\nnamespace App\\Models;\n\nclass User { private $name; }\n"),
			wantKind:     basetypes.KindField,
			wantName:     "name",
			wantPkgName:  "App\\Models",
			wantTypeName: "app\\models\\user",
			wantQualName: "app\\models\\user.name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewPHPExtractor()
			result, err := extractor.Extract("test.php", tt.src, nil)
			if err != nil {
				t.Fatal(err)
			}

			var node *basetypes.Node
			for _, n := range result.Nodes {
				if n.Kind == tt.wantKind && n.Name == tt.wantName {
					node = n
					break
				}
			}
			if node == nil {
				t.Fatalf("expected %s node %q not found", tt.wantKind, tt.wantName)
			}
			if node.PkgName != tt.wantPkgName {
				t.Errorf("expected PkgName %q, got %q", tt.wantPkgName, node.PkgName)
			}
			if node.TypeName != tt.wantTypeName {
				t.Errorf("expected TypeName %q, got %q", tt.wantTypeName, node.TypeName)
			}
			if node.QualName != tt.wantQualName {
				t.Errorf("expected QualName %q, got %q", tt.wantQualName, node.QualName)
			}
		})
	}
}
