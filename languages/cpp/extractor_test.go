package cpp

import (
	"strings"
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
	result, err := extractor.Extract("test.cpp", src)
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
	result, err := extractor.Extract("test.cpp", src)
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
	result, err := extractor.Extract("test.cpp", src)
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
	result, err := extractor.Extract("test.cpp", src)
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
	result, err := extractor.Extract("test.cpp", src)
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
	result, err := extractor.Extract("test.cpp", src)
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
	result, err := extractor.Extract("test.cpp", src)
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
	expectedID := string(classNode.ID) + "#tparam:T"
	if string(tparamNode.ID) != expectedID {
		t.Fatalf("expected param node ID %q, got %q", expectedID, string(tparamNode.ID))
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
	result, err := extractor.Extract("test.cpp", src)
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
	expectedKeyID := string(structNode.ID) + "#tparam:Key"
	expectedValueID := string(structNode.ID) + "#tparam:Value"
	if string(params["Key"].ID) != expectedKeyID {
		t.Fatalf("expected Key param ID %q, got %q", expectedKeyID, string(params["Key"].ID))
	}
	if string(params["Value"].ID) != expectedValueID {
		t.Fatalf("expected Value param ID %q, got %q", expectedValueID, string(params["Value"].ID))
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
	result, err := extractor.Extract("test.cpp", src)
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
	expectedID := string(funcNode.ID) + "#tparam:T"
	if string(tparamNode.ID) != expectedID {
		t.Fatalf("expected param node ID %q, got %q", expectedID, string(tparamNode.ID))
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
	_, err := NewCppExtractor().Extract("test.cpp", src)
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
	result, err := NewCppExtractor().Extract("test.cpp", src)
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
	_, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
}

// TestCppOperatorOverload 测试运算符重载函数节点
func TestCppOperatorOverload(t *testing.T) {
	src := []byte(`struct S {
  S operator+(const S& other);
};

S S::operator+(const S& other) {
  S result;
  return result;
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "operator+" {
			found = true
			if n.Meta == nil || n.Meta["is_operator"] != true {
				t.Fatalf("expected is_operator meta on operator+ node")
			}
			break
		}
	}
	if !found {
		t.Fatal("expected KindFunction node for operator+")
	}
}

// TestCppOperatorCallOperator 测试 operator() 调用
func TestCppOperatorCallOperator(t *testing.T) {
	src := []byte(`struct F {
  int operator()(int x) { return x * 2; }
};

int main() {
  F f;
  int r = f(42);
  return r;
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	var foundOp bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "operator()" {
			foundOp = true
			break
		}
	}
	if !foundOp {
		t.Fatal("expected KindFunction node for operator()")
	}
}

// TestCppOperatorStream 测试 operator<< 流运算符
func TestCppOperatorStream(t *testing.T) {
	src := []byte(`struct S {
  int value;
};

void operator<<(ostream& os, const S& s) {
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && strings.Contains(n.Name, "operator<<") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected KindFunction node for operator<<")
	}
}

// TestCppQtObject 测试 Qt Q_OBJECT 类标记
func TestCppQtObject(t *testing.T) {
	src := []byte(`class MyWidget {
  Q_OBJECT
public:
  void doSomething();
};
`)
	result, err := NewCppExtractor().Extract("test.h", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasQt bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "MyWidget" {
			if n.Meta != nil {
				v, _ := n.Meta[basetypes.MetaQtObject].(bool)
				hasQt = v
			}
			break
		}
	}
	if !hasQt {
		t.Fatal("expected MyWidget to have qt_object=true meta")
	}
}

// TestCppQtSignal 测试 Qt emit 信号调用检测
func TestCppQtSignal(t *testing.T) {
	src := []byte(`class Emitter : public QObject {
  Q_OBJECT
signals:
  void valueChanged(int v);
public:
  void setValue(int v) {
    emit valueChanged(v);
  }
};
`)
	result, err := NewCppExtractor().Extract("test.h", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits {
			if e.Meta != nil && e.Meta["via"] == "qt.signal" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeEmits for Qt signal emission")
	}
}

func TestCppQtNoSignal(t *testing.T) {
	src := []byte(`void handler() {
  process(42);
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits && e.Meta != nil && e.Meta["via"] == "qt.signal" {
			t.Fatalf("unexpected Qt signal edge for non-emit call: %s", e.To)
		}
	}
}

func TestCppFunctionShapeParams(t *testing.T) {
	src := []byte(`int add(int a, int b) { return a + b; }
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			if n.Meta == nil {
				t.Fatal("expected Meta on add function")
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok {
				t.Fatal("expected MetaParams on add function")
			}
			if len(params) != 2 || params[0] != "a" || params[1] != "b" {
				t.Fatalf("expected params [a b], got %v", params)
			}
			ret, ok := n.Meta[basetypes.MetaReturnType].(string)
			if !ok || !strings.Contains(ret, "int") {
				t.Fatalf("expected return_type containing 'int', got %v", ret)
			}
			return
		}
	}
	t.Fatal("expected function node 'add'")
}

// TestCppFunctionShapeComplexParams 测试复杂参数类型签名
func TestCppFunctionShapeComplexParams(t *testing.T) {
	src := []byte(`void process(const std::string& name, int* count) {
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && strings.Contains(n.Name, "process") {
			if n.Meta == nil {
				t.Fatal("expected Meta on process function")
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) < 2 {
				t.Fatalf("expected at least 2 params, got %v", params)
			}
			if params[0] != "name" || params[len(params)-1] != "count" {
				t.Fatalf("expected params [name count], got %v", params)
			}
			return
		}
	}
	t.Fatal("expected function node for process")
}

// TestCppFunctionShapeReturnType 测试返回类型提取
func TestCppFunctionShapeReturnType(t *testing.T) {
	src := []byte(`int getName(int id) {
  return id;
}
`)
	result, err := NewCppExtractor().Extract("test.cpp", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && strings.Contains(n.Name, "getName") {
			if n.Meta == nil {
				t.Fatal("expected Meta on getName function")
			}
			ret, ok := n.Meta[basetypes.MetaReturnType].(string)
			if !ok {
				t.Fatal("expected MetaReturnType on getName function")
			}
			if !strings.Contains(ret, "int") {
				t.Fatalf("expected return_type containing 'int', got %v", ret)
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) < 1 || params[0] != "id" {
				t.Fatalf("expected param 'id', got %v", params)
			}
			return
		}
	}
	t.Fatal("expected function node for getName")
}
