package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_JavaMethod(t *testing.T) {
	src := []byte(`package com.example;
class User { String getName() { return "x"; } }
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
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
	if methodNode.PkgName != "com.example" {
		t.Errorf("PkgName = %q, want %q", methodNode.PkgName, "com.example")
	}
	if methodNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "User")
	}
	wantQual := "com.example.User.getName"
	if methodNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, wantQual)
	}
}

// TestPkgName_JavaField verifies field node PkgName/TypeName/QualName
func TestPkgName_JavaField(t *testing.T) {
	src := []byte(`package com.example;
class User { String name; }
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}
	if fieldNode.PkgName != "com.example" {
		t.Errorf("PkgName = %q, want %q", fieldNode.PkgName, "com.example")
	}
	if fieldNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", fieldNode.TypeName, "User")
	}
	wantQual := "com.example.User.name"
	if fieldNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", fieldNode.QualName, wantQual)
	}
}

// TestPkgName_JavaClass verifies class node PkgName/TypeName/QualName
func TestPkgName_JavaClass(t *testing.T) {
	src := []byte(`package com.example;
class User {}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'User' not found")
	}
	if typeNode.PkgName != "com.example" {
		t.Errorf("PkgName = %q, want %q", typeNode.PkgName, "com.example")
	}
	if typeNode.TypeName != "" {
		t.Errorf("TypeName = %q, want %q", typeNode.TypeName, "")
	}
	wantQual := "com.example.User"
	if typeNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", typeNode.QualName, wantQual)
	}
}

// TestPkgName_JavaInterface verifies interface node PkgName/TypeName/QualName
func TestPkgName_JavaInterface(t *testing.T) {
	src := []byte(`package com.example;
interface Reader {}
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Reader" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'Reader' not found")
	}
	if ifaceNode.PkgName != "com.example" {
		t.Errorf("PkgName = %q, want %q", ifaceNode.PkgName, "com.example")
	}
	if ifaceNode.TypeName != "" {
		t.Errorf("TypeName = %q, want %q", ifaceNode.TypeName, "")
	}
	wantQual := "com.example.Reader"
	if ifaceNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", ifaceNode.QualName, wantQual)
	}
}

// TestPkgName_JavaEnumMember verifies enum member node PkgName/TypeName
func TestPkgName_JavaEnumMember(t *testing.T) {
	src := []byte(`package com.example;
enum Color { RED, GREEN }
`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		wantPkg  string
		wantType string
	}{
		{"RED", "com.example", "Color"},
		{"GREEN", "com.example", "Color"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var node *basetypes.Node
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindEnumMember && n.Name == tt.name {
					node = n
					break
				}
			}
			if node == nil {
				t.Fatalf("expected enum member node %q not found", tt.name)
			}
			if node.PkgName != tt.wantPkg {
				t.Errorf("PkgName = %q, want %q", node.PkgName, tt.wantPkg)
			}
			if node.TypeName != tt.wantType {
				t.Errorf("TypeName = %q, want %q", node.TypeName, tt.wantType)
			}
		})
	}
}
