package c_lang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractFunction 测试函数提取
func TestExtractFunction(t *testing.T) {
	src := []byte(`int add(int left, int right) {
    return left + right;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'add' not found")
	}
	if funcNode.ArgCount == nil || *funcNode.ArgCount != 2 {
		t.Fatalf("expected function arg count 2, got %#v", funcNode.ArgCount)
	}
	if funcNode.StartLine != 1 {
		t.Fatalf("expected start line 1, got %d", funcNode.StartLine)
	}
}

// TestExtractStruct 测试结构体提取
func TestExtractStruct(t *testing.T) {
	src := []byte(`struct Point {
    double x;
    double y;
};
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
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
		t.Fatal("expected struct node 'Point' not found")
	}
}

// TestExtractInclude 测试 include 提取
func TestExtractInclude(t *testing.T) {
	src := []byte(`#include <stdio.h>
#include "header.h"

int main() {
    return 0;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var includeCount int
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports {
			includeCount++
		}
	}
	if includeCount < 2 {
		t.Errorf("expected at least 2 include edges, got %d", includeCount)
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
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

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

// TestExtractPrototype 测试函数原型提取
func TestExtractPrototype(t *testing.T) {
	src := []byte(`int add(int a, int b);

int add(int a, int b) {
    return a + b;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'add' not found")
	}
	if funcNode.ArgCount == nil || *funcNode.ArgCount != 2 {
		t.Fatalf("expected function/prototype arg count 2, got %#v", funcNode.ArgCount)
	}
	// 函数定义（第3行）应该覆盖原型（第1行），只产生一个节点
	// 更精确地说，原型先出现并生成节点，函数定义被去重
	if funcNode.StartLine != 1 {
		t.Fatalf("expected start line 1 (prototype), got %d", funcNode.StartLine)
	}
}

func TestExtractCallEdgeArgCount(t *testing.T) {
	src := []byte(`void run(void) {
    ping(1, 2);
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		toNode := basetypes.ParseToNode(edge.To)
		if toNode.Name == "ping" {
			if edge.ArgCount == nil || *edge.ArgCount != 2 {
				t.Fatalf("expected call edge arg count 2, got %#v", edge.ArgCount)
			}
			return
		}
	}

	t.Fatal("expected unresolved call edge to ping")
}

// TestLanguage 测试语言名称
func TestLanguage(t *testing.T) {
	extractor := NewCExtractor()
	if extractor.Language() != "c" {
		t.Errorf("expected language 'c', got %s", extractor.Language())
	}
}

// TestExtensions 测试文件扩展名
func TestExtensions(t *testing.T) {
	extractor := NewCExtractor()
	exts := extractor.Extensions()
	if len(exts) != 2 {
		t.Errorf("expected 2 extensions, got %d", len(exts))
	}
}

func TestExtractFieldNodeAndMemberOfEdge(t *testing.T) {
	src := []byte(`struct Point {
    double x;
    double y;
};
`)
	result, err := NewCExtractor().Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldIDs := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Point" {
			if node.StartLine != 1 {
				t.Fatalf("expected start line 1, got %d", node.StartLine)
			}
		}
		if node.Kind == basetypes.KindField {
			fieldIDs[string(node.ID)] = true
			if node.Meta[basetypes.MetaReceiver] != "Point" {
				t.Fatalf("expected field receiver Point, got %#v", node.Meta[basetypes.MetaReceiver])
			}
		}
	}

	var classID basetypes.NodeString
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Point" {
			classID = node.ID
			break
		}
	}
	if classID == "" {
		t.Fatal("expected Point type node not found")
	}

	// 验证字段 node 的 ID 格式
	var xID, yID basetypes.NodeString
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField {
			if node.Name == "x" {
				xID = node.ID
			}
			if node.Name == "y" {
				yID = node.ID
			}
		}
	}
	if xID == "" {
		t.Fatal("expected field 'x' not found")
	}
	if yID == "" {
		t.Fatal("expected field 'y' not found")
	}
	if !fieldIDs[string(xID)] {
		t.Fatal("expected field node x not in fieldIDs map")
	}
	if !fieldIDs[string(yID)] {
		t.Fatal("expected field node y not in fieldIDs map")
	}

	var memberOfCount int
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.To == classID {
			if edge.From != xID && edge.From != yID {
				t.Fatalf("expected member_of from a field to Point, got %s", edge.From)
			}
			memberOfCount++
		}
	}
	if memberOfCount < 2 {
		t.Fatalf("expected at least 2 member_of edges, got %d", memberOfCount)
	}
}

func TestExtractFieldWriteEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`struct Point {
    int x;
};

void run() {
    struct Point p;
    p.x = 1;
}
`)
	result, err := NewCExtractor().Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	// 查找 run 函数的 ID
	var callerID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			callerID = n.ID
			break
		}
	}
	if callerID == "" {
		t.Fatal("expected function 'run' not found")
	}

	// 查找 Point.x 字段的 ID
	var fieldID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "x" {
			fieldID = n.ID
			break
		}
	}
	if fieldID == "" {
		t.Fatal("expected field 'x' not found")
	}

	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.From == callerID && edge.To == fieldID {
			if edge.Meta[basetypes.MetaReceiverType] != "Point" {
				t.Fatalf("expected receiver_type Point, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected write edge from run to Point.x")
}

func TestExtractFieldReadEdgeForExplicitLocalType(t *testing.T) {
	src := []byte(`struct Point {
    int x;
};

void run() {
    struct Point p;
    int val = p.x;
}
`)
	result, err := NewCExtractor().Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var callerID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			callerID = n.ID
			break
		}
	}
	if callerID == "" {
		t.Fatal("expected function 'run' not found")
	}

	var fieldID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "x" {
			fieldID = n.ID
			break
		}
	}
	if fieldID == "" {
		t.Fatal("expected field 'x' not found")
	}

	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == callerID && edge.To == fieldID {
			if edge.Meta[basetypes.MetaReceiverType] != "Point" {
				t.Fatalf("expected receiver_type Point, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected read edge from run to Point.x")
}

func TestExtractFuncPtrTypedef(t *testing.T) {
	src := []byte(`typedef int (*Callback)(int, void*);
`)
	result, err := NewCExtractor().Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Callback" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		// 打印所有节点以便调试
		t.Log("extracted nodes:")
		for _, n := range result.Nodes {
			t.Logf("  Kind=%s Name=%s ID=%s", n.Kind, n.Name, n.ID)
		}
		t.Fatal("expected type node 'Callback' (function pointer typedef) not found")
	}
	if typeNode.Meta == nil || typeNode.Meta["function_pointer"] != true {
		t.Fatal("expected function pointer typedef to have function_pointer meta")
	}
}

func TestExtractFuncPtrTypedefCombined(t *testing.T) {
	src := []byte(`typedef int (*Callback)(int, void*);
typedef struct { int x; } Point;
`)
	result, err := NewCExtractor().Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var foundFuncPtr, foundStruct bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Callback" {
			foundFuncPtr = true
		}
		if n.Kind == basetypes.KindType && n.Name == "Point" {
			foundStruct = true
		}
	}
	if !foundFuncPtr {
		t.Fatal("expected function pointer type 'Callback' not found")
	}
	if !foundStruct {
		t.Fatal("expected struct type 'Point' not found")
	}
}

func TestCFunctionShapeParams(t *testing.T) {
	src := []byte(`int add(int a, int b) { return a + b; }
`)
	result, err := NewCExtractor().Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			if n.Meta == nil {
				t.Fatal("expected Meta on add function")
			}
			params, ok := n.Meta[basetypes.MetaParams].([]string)
			if !ok || len(params) != 2 || params[0] != "a" || params[1] != "b" {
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

func TestCFunctionShapePtrParam(t *testing.T) {
	src := []byte(`void process(const char* name, int* count) {}
`)
	result, err := NewCExtractor().Extract("test.c", src)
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
			if params[0] != "name" || params[1] != "count" {
				t.Fatalf("expected params [name count], got %v", params)
			}
			return
		}
	}
	t.Fatal("expected function node 'process'")
}

func TestExtractEnum(t *testing.T) {
	src := []byte(`enum Color {
    RED,
    GREEN,
    BLUE
};
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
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
		t.Fatal("expected enum type node 'Color' not found")
	}
	if enumNode.StartLine != 1 {
		t.Fatalf("expected start line 1, got %d", enumNode.StartLine)
	}
}

func TestExtractTypedef(t *testing.T) {
	src := []byte(`typedef int my_int;
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "my_int" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'my_int' (typedef) not found")
	}
}

func TestExtractConstVariable(t *testing.T) {
	src := []byte(`const int MAX_COUNT = 100;
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var constNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindConstant && n.Name == "MAX_COUNT" {
			constNode = n
			break
		}
	}
	if constNode == nil {
		t.Fatal("expected constant node 'MAX_COUNT' not found, got node kinds:")
		for _, n := range result.Nodes {
			t.Logf("  Kind=%s Name=%s", n.Kind, n.Name)
		}
	}
}

func TestExtractMacroFunc(t *testing.T) {
	src := []byte(`#define SQUARE(x) ((x) * (x))
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var macroCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMacro {
			macroCount++
		}
	}
	if macroCount < 1 {
		t.Fatal("expected at least 1 macro node for SQUARE(x)")
	}
}

func TestExtractGlobalVariable(t *testing.T) {
	src := []byte(`int global_counter = 0;
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src)
	if err != nil {
		t.Fatal(err)
	}

	var varNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "global_counter" {
			varNode = n
			break
		}
	}
	if varNode == nil {
		t.Fatal("expected variable node 'global_counter' not found")
	}
}
