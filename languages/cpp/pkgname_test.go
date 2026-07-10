package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPkgName_CppFunctionWithNamespace(t *testing.T) {
	src := []byte(`namespace ns {
void hello() {}
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src)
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
	if funcNode.PkgName != "ns" {
		t.Errorf("PkgName = %q, want %q", funcNode.PkgName, "ns")
	}
	if funcNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for top-level function", funcNode.TypeName)
	}
	if funcNode.QualName != "ns.hello" {
		t.Errorf("QualName = %q, want %q", funcNode.QualName, "ns.hello")
	}
}

func TestPkgName_CppMethodWithNamespace(t *testing.T) {
	src := []byte(`namespace ns {
class User {
    void get_name() {}
};
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src)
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
	if methodNode.PkgName != "ns" {
		t.Errorf("PkgName = %q, want %q", methodNode.PkgName, "ns")
	}
	if methodNode.TypeName != "User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "User")
	}
	if methodNode.QualName != "ns.User.get_name" {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, "ns.User.get_name")
	}
}

func TestPkgName_CppFunctionNoNamespace(t *testing.T) {
	src := []byte(`void hello() {}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src)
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
		t.Errorf("PkgName = %q, want empty", funcNode.PkgName)
	}
	if funcNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for top-level function", funcNode.TypeName)
	}
}

func TestPkgName_CppClass(t *testing.T) {
	src := []byte(`namespace ns {
class User {};
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src)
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
		t.Fatal("expected type node 'User' not found")
	}
	if classNode.PkgName != "ns" {
		t.Errorf("PkgName = %q, want %q", classNode.PkgName, "ns")
	}
	if classNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for class type", classNode.TypeName)
	}
	if classNode.QualName != "ns.User" {
		t.Errorf("QualName = %q, want %q", classNode.QualName, "ns.User")
	}
}
