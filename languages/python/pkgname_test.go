package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgNameFunction(t *testing.T) {
	src := []byte(`def hello(): return "world"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/test.py", src, nil)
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
	if funcNode.PkgName != "app" {
		t.Fatalf("expected PkgName 'app', got %q", funcNode.PkgName)
	}
	if funcNode.TypeName != "" {
		t.Fatalf("expected TypeName empty for top-level function, got %q", funcNode.TypeName)
	}
	if funcNode.QualName != "app.hello" {
		t.Fatalf("expected QualName 'app.hello', got %q", funcNode.QualName)
	}
}

func TestPkgNameMethod(t *testing.T) {
	src := []byte(`class User:
    def get_name(self):
        return "x"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/test.py", src, nil)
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
	if methodNode.PkgName != "app" {
		t.Fatalf("expected PkgName 'app', got %q", methodNode.PkgName)
	}
	if methodNode.TypeName != "User" {
		t.Fatalf("expected TypeName 'User', got %q", methodNode.TypeName)
	}
	if methodNode.QualName != "app.User.get_name" {
		t.Fatalf("expected QualName 'app.User.get_name', got %q", methodNode.QualName)
	}
}

// TestPkgNameClass verifies the PkgName, TypeName, and QualName of class nodes.
func TestPkgNameClass(t *testing.T) {
	src := []byte(`class User: pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var classNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "User" {
			classNode = n
			break
		}
	}
	if classNode == nil {
		t.Fatal("expected class node 'User' not found")
	}
	if classNode.PkgName != "app" {
		t.Errorf("expected PkgName 'app', got %q", classNode.PkgName)
	}
	if classNode.TypeName != "" {
		t.Errorf("expected TypeName empty for class, got %q", classNode.TypeName)
	}
	if classNode.QualName != "app.User" {
		t.Errorf("expected QualName 'app.User', got %q", classNode.QualName)
	}
}
