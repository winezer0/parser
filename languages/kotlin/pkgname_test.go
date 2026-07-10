package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgNameFunction(t *testing.T) {
	src := []byte(`fun hello(): String = "world"
`)
	extractor := NewKotlinExtractor()
	result, err := extractor.Extract("test.kt", src)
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
	result, err := extractor.Extract("test.kt", src)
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
