package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgNameFunction(t *testing.T) {
	src := []byte(`def hello(): return "world"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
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
	if funcNode.PkgName != "test" {
		t.Fatalf("expected PkgName 'test', got %q", funcNode.PkgName)
	}
	if funcNode.TypeName != "" {
		t.Fatalf("expected TypeName empty for top-level function, got %q", funcNode.TypeName)
	}
	if funcNode.QualName != "test.hello" {
		t.Fatalf("expected QualName 'test.hello', got %q", funcNode.QualName)
	}
}

func TestPkgNameMethod(t *testing.T) {
	src := []byte(`class User:
    def get_name(self):
        return "x"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "get_name" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'get_name' not found")
	}
	if methodNode.PkgName != "test" {
		t.Fatalf("expected PkgName 'test', got %q", methodNode.PkgName)
	}
	if methodNode.TypeName != "User" {
		t.Fatalf("expected TypeName 'User', got %q", methodNode.TypeName)
	}
	if methodNode.QualName != "test.User.get_name" {
		t.Fatalf("expected QualName 'test.User.get_name', got %q", methodNode.QualName)
	}
}
