package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgNameFunction(t *testing.T) {
	src := []byte(`fun hello(): String = "world"
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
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
	if funcNode.PkgName != "" {
		t.Fatalf("expected PkgName empty for source without package, got %q", funcNode.PkgName)
	}
	if funcNode.TypeName != "" {
		t.Fatalf("expected TypeName empty for top-level function, got %q", funcNode.TypeName)
	}
	if funcNode.QualName != "" {
		t.Fatalf("expected QualName empty for top-level function without package, got %q", funcNode.QualName)
	}
}

func TestPkgNameMethod(t *testing.T) {
	src := []byte(`class User {
    fun getName(): String = "x"
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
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
	if methodNode.PkgName != "" {
		t.Fatalf("expected PkgName empty for source without package, got %q", methodNode.PkgName)
	}
	if methodNode.TypeName != "User" {
		t.Fatalf("expected TypeName 'User', got %q", methodNode.TypeName)
	}
	if methodNode.QualName != ".User.getName" {
		t.Fatalf("expected QualName '.User.getName', got %q", methodNode.QualName)
	}
}

// TestPkgName_Field verifies the PkgName/TypeName/QualName of the attribute node within the class
func TestPkgName_Field(t *testing.T) {
	src := []byte(`class User {
    val name: String = "x"
}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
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
	if fieldNode.PkgName != "" {
		t.Errorf("PkgName = %q, want %q", fieldNode.PkgName, "")
	}
	if fieldNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", fieldNode.TypeName, "User")
	}
	wantQual := ".User.name"
	if fieldNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", fieldNode.QualName, wantQual)
	}
}

// TestPkgName_Class verifies the PkgName/TypeName/QualName of the class node (no package name)
func TestPkgName_Class(t *testing.T) {
	src := []byte(`class User {}
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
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
	if typeNode.PkgName != "" {
		t.Errorf("PkgName = %q, want %q", typeNode.PkgName, "")
	}
	if typeNode.TypeName != "" {
		t.Errorf("TypeName = %q, want %q", typeNode.TypeName, "")
	}
	if typeNode.QualName != "" {
		t.Errorf("QualName = %q, want %q", typeNode.QualName, "")
	}
}

// TestPkgName_EnumMember verifies the PkgName/TypeName of the enumeration member node
func TestPkgName_EnumMember(t *testing.T) {
	src := []byte(`enum class Color { RED, GREEN }
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		wantPkg  string
		wantType string
	}{
		{"RED", "", ""},
		{"GREEN", "", ""},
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
