package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractClass tests class extraction
func TestExtractClass(t *testing.T) {
	src := []byte(`class User {
public:
    std::string getName() { return name; }
private:
    std::string name;
};
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the class node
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
}

// TestExtractFunction tests function extraction
func TestExtractFunction(t *testing.T) {
	src := []byte(`int sum(int left, int right) {
    return left + right;
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the function node
	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "sum" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'sum' not found")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(2) {
		t.Fatalf("expected function arg count 2, got %#v", funcNode.ArgCount)
	}
}

func TestExtractVariadicOnlyFunctionAllowsZeroArguments(t *testing.T) {
	src := []byte(`void log(...) {
}
`)
	result, err := NewCppExtractor().Extract("variadic.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindFunction && node.Name == "log" {
			if node.ArgCount == nil || node.ArgCount.String() != "0..*" {
				t.Fatalf("variadic-only function ArgCount = %#v, want 0..*", node.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected variadic function node log")
}

// TestExtractStruct tests struct extraction
func TestExtractStruct(t *testing.T) {
	src := []byte(`struct Point {
    double x;
    double y;
};
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the struct node
	var structNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Point" {
			structNode = n
			break
		}
	}
	if structNode == nil {
		t.Fatal("expected struct node 'Point' not found")
	}
}

// TestExtractInclude tests include extraction  include
func TestExtractInclude(t *testing.T) {
	src := []byte(`#include <iostream>
#include "header.h"

int main() {
    return 0;
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find include nodes
	var includeCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport {
			includeCount++
		}
	}
	if includeCount < 2 {
		t.Errorf("expected at least 2 include nodes, got %d", includeCount)
	}
	if len(result.ImportBindingFacts) != 2 {
		t.Fatalf("expected two structured include facts, got %#v", result.ImportBindingFacts)
	}
	if result.ImportBindingFacts[0].BindingKind != basetypes.ImportBindingKindSideEffect {
		t.Fatalf("include binding kind = %q, want side_effect", result.ImportBindingFacts[0].BindingKind)
	}
	imports := make(map[string]basetypes.ToNode)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ToNodeFromID(edge.To)
		imports[toNode.PkgName] = toNode
	}
	if imports["iostream"].ImportType != basetypes.ImportTypeFile {
		t.Fatalf("expected iostream import target, got %#v", imports)
	}
	if imports["header.h"].Name != "header.h" {
		t.Fatalf("expected header.h import target, got %#v", imports)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeImports {
			continue
		}
		to := basetypes.ToNodeFromID(edge.To)
		if to.IsResolved {
			t.Fatalf("import target must remain unresolved until binding: %#v", to)
		}
		if to.NodeKind != basetypes.KindImport {
			t.Fatalf("import target kind = %q, want %q", to.NodeKind, basetypes.KindImport)
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeContains {
			continue
		}
		to := basetypes.ToNodeFromID(edge.To)
		if to.NodeKind != basetypes.KindImport || !to.IsResolved {
			continue
		}
		found := false
		for _, node := range result.Nodes {
			if node != nil && node.ID == edge.To && node.Kind == basetypes.KindImport {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("contains edge target is not the emitted import node: %q", edge.To)
		}
	}
}

// TestExtractMacro tests macro extraction
func TestExtractMacro(t *testing.T) {
	src := []byte(`#define MAX_SIZE 1024
#define SQUARE(x) ((x) * (x))

int main() {
    return 0;
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find macro nodes
	var macroCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMacro {
			macroCount++
		}
	}
	if macroCount < 2 {
		t.Errorf("expected at least 2 macro nodes, got %d", macroCount)
	}
}

// TestExtractMethod tests method extraction (simplified test)
func TestExtractMethod(t *testing.T) {
	src := []byte(`class Calc {
public:
    int add(int a, int b);
};

int Calc::add(int a, int b) { return a + b; }
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the function node
	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected method node 'add' not found")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(2) {
		t.Fatalf("expected method arg count 2, got %#v", funcNode.ArgCount)
	}
}

// TestLanguage tests language name
func TestLanguage(t *testing.T) {
	extractor := NewCppExtractor()
	if extractor.Language() != "cpp" {
		t.Errorf("expected language 'cpp', got %s", extractor.Language())
	}
}

// TestExtractTemplateClass tests template class parameter extraction
func TestExtractTemplateClass(t *testing.T) {
	src := []byte(`template<typename T>
class Container {
public:
    T get() { return value; }
private:
    T value;
};
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the class node
	var classNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Container" {
			classNode = n
			break
		}
	}
	if classNode == nil {
		t.Fatal("expected class node 'Container' not found")
	}

	// Find the template parameter node
	var tparamNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam && n.Name == "T" {
			tparamNode = n
			break
		}
	}
	if tparamNode == nil {
		t.Fatal("expected generic param node 'T' not found")
	}
	// Parse ID via ParseToNode to verify key fields ID
	tn := basetypes.ToNodeFromID(tparamNode.ID)
	if tn.NodeKind != basetypes.KindGenericParam {
		t.Fatalf("expected KindGenericParam, got %q", tn.NodeKind)
	}
	if tn.Name != "T" {
		t.Fatalf("expected name 'T', got %q", tn.Name)
	}
}

// TestExtractTemplateStruct tests template struct multi-parameter extraction
func TestExtractTemplateStruct(t *testing.T) {
	src := []byte(`template<typename Key, typename Value>
struct Map {
    Key k;
    Value v;
};
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the struct node
	var structNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Map" {
			structNode = n
			break
		}
	}
	if structNode == nil {
		t.Fatal("expected struct node 'Map' not found")
	}

	// Find two template parameters
	params := make(map[string]*basetypes.Node)
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam {
			params[n.Name] = n
		}
	}
	if params["Key"] == nil {
		t.Fatal("expected generic param 'Key' not found")
	}
	if params["Value"] == nil {
		t.Fatal("expected generic param 'Value' not found")
	}
	// Verify fields via ParseToNode instead of hardcoded ID format ID
	for _, expect := range []string{"Key", "Value"} {
		tn := basetypes.ToNodeFromID(params[expect].ID)
		if tn.NodeKind != basetypes.KindGenericParam {
			t.Fatalf("expected KindGenericParam for %q, got %q", expect, tn.NodeKind)
		}
		if tn.Name != expect {
			t.Fatalf("expected name %q, got %q", expect, tn.Name)
		}
	}
}

// TestExtractTemplateFunction tests template function parameter extraction
func TestExtractTemplateFunction(t *testing.T) {
	src := []byte(`template<typename T>
T max(T a, T b) {
    return a > b ? a : b;
}
`)
	extractor := NewCppExtractor()
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the function node
	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "max" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'max' not found")
	}

	// Find the template parameter
	var tparamNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindGenericParam && n.Name == "T" {
			tparamNode = n
			break
		}
	}
	if tparamNode == nil {
		t.Fatal("expected generic param node 'T' for function not found")
	}
	// Verify fields via ParseToNode instead of hardcoded ID format
	tn := basetypes.ToNodeFromID(tparamNode.ID)
	if tn.NodeKind != basetypes.KindGenericParam {
		t.Fatalf("expected KindGenericParam, got %q", tn.NodeKind)
	}
	if tn.Name != "T" {
		t.Fatalf("expected name 'T', got %q", tn.Name)
	}
}

// TestExtensions tests file extensions
func TestExtensions(t *testing.T) {
	extractor := NewCppExtractor()
	exts := extractor.Extensions()
	if len(exts) != 5 {
		t.Errorf("expected 5 extensions, got %d", len(exts))
	}
}

// TestCppUsingNamespace tests using namespace expansion to make types resolvable  using namespace
func TestCppUsingNamespace(t *testing.T) {
	src := []byte(`#include <string>
using namespace std;

int main() {
    string s;
    return 0;
}
`)
	_, err := NewCppExtractor().Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCppUsingNamespaceExpandType(t *testing.T) {
	src := []byte(`namespace ns {
  struct Data { int x; };
}
using namespace ns;

int main() {
    Data d;
    d.x = 42;
    return 0;
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Verify struct Data node exists (name may not include namespace prefix)
	var hasData bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && (n.Name == "Data" || n.Name == "ns::Data") {
			hasData = true
			break
		}
	}
	if !hasData {
		t.Fatal("expected Data type node (inside namespace ns)")
	}
}

func TestCppUsingDeclOnly(t *testing.T) {
	src := []byte(`using std::string;
`)
	_, err := NewCppExtractor().Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}
