package c_lang

import (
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
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := extractor.Extract("test.c", src, nil)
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
	result, err := NewCExtractor().Extract("test.c", src, nil)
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
			fieldIDs[node.ID] = true
			if node.Meta[basetypes.MetaReceiver] != "Point" {
				t.Fatalf("expected field receiver Point, got %#v", node.Meta[basetypes.MetaReceiver])
			}
		}
	}

	var classID string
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
	var xID, yID string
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
	if !fieldIDs[xID] {
		t.Fatal("expected field node x not in fieldIDs map")
	}
	if !fieldIDs[yID] {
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
	result, err := NewCExtractor().Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// 查找 run 函数的 ID
	var callerID string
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
	var fieldID string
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
	result, err := NewCExtractor().Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var callerID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "run" {
			callerID = n.ID
			break
		}
	}
	if callerID == "" {
		t.Fatal("expected function 'run' not found")
	}

	var fieldID string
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
