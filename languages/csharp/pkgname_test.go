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
	result, err := extractor.Extract("test.cs", src)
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
