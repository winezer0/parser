package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgNameMethod(t *testing.T) {
	src := []byte(`namespace MyApp.Models {
    class User {
        string GetName() { return "x"; }
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "GetName" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'GetName' not found")
	}
	if methodNode.PkgName != "MyApp.Models" {
		t.Fatalf("expected PkgName 'MyApp.Models', got %q", methodNode.PkgName)
	}
	if methodNode.TypeName != "User" {
		t.Fatalf("expected TypeName 'User', got %q", methodNode.TypeName)
	}
	if methodNode.QualName != "MyApp.Models.User.GetName" {
		t.Fatalf("expected QualName 'MyApp.Models.User.GetName', got %q", methodNode.QualName)
	}
}

// TestPkgName_Field validates the PkgName/TypeName/QualName of the field node
func TestPkgName_Field(t *testing.T) {
	src := []byte(`namespace MyApp {
    class User {
        string name;
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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
	if fieldNode.PkgName != "MyApp" {
		t.Errorf("PkgName = %q, want %q", fieldNode.PkgName, "MyApp")
	}
	if fieldNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", fieldNode.TypeName, "User")
	}
	wantQual := "MyApp.User.name"
	if fieldNode.QualName != wantQual {
		t.Errorf("QualName = %q, want %q", fieldNode.QualName, wantQual)
	}
}

// TestPkgName_Class verifies the PkgName/TypeName/QualName of the class node (directly constructed by emitContainer without using emitter)
func TestPkgName_Class(t *testing.T) {
	src := []byte(`namespace MyApp {
    class User {}
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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
	// emitContainer now sets PkgName and QualName via UpdateQualName
	if typeNode.PkgName != "MyApp" {
		t.Errorf("PkgName = %q, want %q", typeNode.PkgName, "MyApp")
	}
	if typeNode.TypeName != "" {
		t.Errorf("TypeName = %q, want %q", typeNode.TypeName, "")
	}
	if typeNode.QualName != "MyApp.User" {
		t.Errorf("QualName = %q, want %q", typeNode.QualName, "MyApp.User")
	}
}

// TestPkgName_Interface verifies the PkgName/TypeName/QualName of the interface node (directly constructed by emitContainer without using emitter)
func TestPkgName_Interface(t *testing.T) {
	src := []byte(`namespace MyApp {
    interface IReader {}
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "IReader" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'IReader' not found")
	}
	// emitContainer now sets PkgName and QualName via UpdateQualName
	if ifaceNode.PkgName != "MyApp" {
		t.Errorf("PkgName = %q, want %q", ifaceNode.PkgName, "MyApp")
	}
	if ifaceNode.TypeName != "" {
		t.Errorf("TypeName = %q, want %q", ifaceNode.TypeName, "")
	}
	if ifaceNode.QualName != "MyApp.IReader" {
		t.Errorf("QualName = %q, want %q", ifaceNode.QualName, "MyApp.IReader")
	}
}
