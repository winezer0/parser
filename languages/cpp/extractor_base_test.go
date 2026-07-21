package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractClass 测试类提取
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

	// 查找类节点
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

// TestExtractFunction 测试函数提取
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

	// 查找函数节点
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
	if funcNode.ArgCount == nil || *funcNode.ArgCount != 2 {
		t.Fatalf("expected function arg count 2, got %#v", funcNode.ArgCount)
	}
}

// TestExtractStruct 测试结构体提取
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

	// 查找结构体节点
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

// TestExtractInclude 测试 include 提取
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

	// 查找 include 节点
	var includeCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport {
			includeCount++
		}
	}
	if includeCount < 2 {
		t.Errorf("expected at least 2 include nodes, got %d", includeCount)
	}
	imports := make(map[string]basetypes.ToNode)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ParseToNode(edge.To)
		imports[toNode.PkgName] = toNode
	}
	if imports["iostream"].ImportType != basetypes.ImportTypeFile {
		t.Fatalf("expected iostream import target, got %#v", imports)
	}
	if imports["header.h"].Name != "header.h" {
		t.Fatalf("expected header.h import target, got %#v", imports)
	}
}

// TestExtractMacro 测试宏提取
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

	// 查找宏节点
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

// TestExtractMethod 测试方法提取（简化测试）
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

	// 查找函数节点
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
	if funcNode.ArgCount == nil || *funcNode.ArgCount != 2 {
		t.Fatalf("expected method arg count 2, got %#v", funcNode.ArgCount)
	}
}

// TestLanguage 测试语言名称
func TestLanguage(t *testing.T) {
	extractor := NewCppExtractor()
	if extractor.Language() != "cpp" {
		t.Errorf("expected language 'cpp', got %s", extractor.Language())
	}
}

// TestExtractTemplateClass 测试模板类参数提取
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

	// 查找类节点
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

	// 查找模板参数节点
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
	// 通过 ParseToNode 解析 ID，验证关键字段
	tn := basetypes.ParseToNode(tparamNode.ID)
	if tn.NodeKind != basetypes.KindGenericParam {
		t.Fatalf("expected KindGenericParam, got %q", tn.NodeKind)
	}
	if tn.Name != "T" {
		t.Fatalf("expected name 'T', got %q", tn.Name)
	}
}

// TestExtractTemplateStruct 测试模板结构体多参数提取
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

	// 查找结构体节点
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

	// 查找两个模板参数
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
	// 通过 ParseToNode 验证字段而非硬编码 ID 格式
	for _, expect := range []string{"Key", "Value"} {
		tn := basetypes.ParseToNode(params[expect].ID)
		if tn.NodeKind != basetypes.KindGenericParam {
			t.Fatalf("expected KindGenericParam for %q, got %q", expect, tn.NodeKind)
		}
		if tn.Name != expect {
			t.Fatalf("expected name %q, got %q", expect, tn.Name)
		}
	}
}

// TestExtractTemplateFunction 测试模板函数参数提取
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

	// 查找函数节点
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

	// 查找模板参数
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
	// 通过 ParseToNode 验证字段
	tn := basetypes.ParseToNode(tparamNode.ID)
	if tn.NodeKind != basetypes.KindGenericParam {
		t.Fatalf("expected KindGenericParam, got %q", tn.NodeKind)
	}
	if tn.Name != "T" {
		t.Fatalf("expected name 'T', got %q", tn.Name)
	}
}

// TestExtensions 测试文件扩展名
func TestExtensions(t *testing.T) {
	extractor := NewCppExtractor()
	exts := extractor.Extensions()
	if len(exts) != 5 {
		t.Errorf("expected 5 extensions, got %d", len(exts))
	}
}

// TestCppUsingNamespace 测试 using namespace 展开使类型可解析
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
	// 验证 struct Data 节点存在（名称可能不包含命名空间前缀）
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
