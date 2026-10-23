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
	result, err := extractor.Extract("test.cpp", src, nil)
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
	if funcNode.QualName != "ns::hello" {
		t.Errorf("QualName = %q, want %q", funcNode.QualName, "ns::hello")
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
	result, err := extractor.Extract("test.cpp", src, nil)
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
	if methodNode.TypeName != "ns::User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "ns::User")
	}
	if methodNode.QualName != "ns::User::get_name" {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, "ns::User::get_name")
	}
}

func TestPkgName_CppFunctionNoNamespace(t *testing.T) {
	src := []byte(`void hello() {}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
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
	result, err := extractor.Extract("test.cpp", src, nil)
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
	if classNode.QualName != "ns::User" {
		t.Errorf("QualName = %q, want %q", classNode.QualName, "ns::User")
	}
}

// TestPkgName_CppClassField verifies PkgName/TypeName of class fields  PkgName/TypeName
func TestPkgName_CppClassField(t *testing.T) {
	src := []byte(`namespace ns {
class User {
    int age;
};
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "age" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'age' not found")
	}
	if fieldNode.PkgName != "ns" {
		t.Errorf("PkgName = %q, want %q", fieldNode.PkgName, "ns")
	}
	if fieldNode.TypeName != "ns::User" {
		t.Errorf("TypeName = %q, want %q", fieldNode.TypeName, "ns::User")
	}
	if fieldNode.QualName != "ns::User::age" {
		t.Errorf("QualName = %q, want %q", fieldNode.QualName, "ns::User::age")
	}
}

// TestPkgName_CppStruct verifies PkgName/TypeName/QualName of struct types  struct  PkgName/TypeName/QualName
func TestPkgName_CppStruct(t *testing.T) {
	src := []byte(`namespace ns {
struct Point {
    int x;
};
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var structNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Point" {
			structNode = n
			break
		}
	}
	if structNode == nil {
		t.Fatal("expected type node 'Point' not found")
	}
	if structNode.PkgName != "ns" {
		t.Errorf("PkgName = %q, want %q", structNode.PkgName, "ns")
	}
	if structNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for struct type", structNode.TypeName)
	}
	if structNode.QualName != "ns::Point" {
		t.Errorf("QualName = %q, want %q", structNode.QualName, "ns::Point")
	}
}

// TestPkgName_CppEnum verifies PkgName/TypeName/QualName of enum types  enum  PkgName/TypeName/QualName
func TestPkgName_CppEnum(t *testing.T) {
	src := []byte(`namespace ns {
enum Color { RED, GREEN };
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Color" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected type node 'Color' not found")
	}
	if enumNode.PkgName != "ns" {
		t.Errorf("PkgName = %q, want %q", enumNode.PkgName, "ns")
	}
	if enumNode.TypeName != "" {
		t.Errorf("TypeName = %q, want empty for enum type", enumNode.TypeName)
	}
	if enumNode.QualName != "ns::Color" {
		t.Errorf("QualName = %q, want %q", enumNode.QualName, "ns::Color")
	}
}

// TestPkgName_CppQualName verifies the correct format of fully qualified names
func TestPkgName_CppQualName(t *testing.T) {
	src := []byte(`namespace ns {
class User {
    void get_name() {}
};
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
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
	if methodNode.QualName != "ns::User::get_name" {
		t.Errorf("QualName = %q, want %q", methodNode.QualName, "ns::User::get_name")
	}
	// Verify TypeName is set on the method
	if methodNode.TypeName != "ns::User" {
		t.Errorf("TypeName = %q, want %q", methodNode.TypeName, "ns::User")
	}
}
