package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCDataflow_LocalVarValueFlow(t *testing.T) {
	src := []byte(`int run() {
    int x = 42;
    return x;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'x' not found")
	}
	var valueFlow bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			valueFlow = true
			break
		}
	}
	if !valueFlow {
		t.Fatal("expected EdgeValueFlow from literal to local x")
	}
}

func TestCDataflow_AssignmentReusesLocal(t *testing.T) {
	src := []byte(`int run() {
    int x = 1;
    x = 42;
    return x;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'x' not found")
	}
	var valueFlowCount int
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			valueFlowCount++
		}
	}
	if valueFlowCount < 2 {
		t.Fatalf("expected 2 EdgeValueFlow to x (init + assign), got %d", valueFlowCount)
	}
}

func TestCDataflow_CallArgEdge(t *testing.T) {
	src := []byte(`int add(int a, int b) {
    return a + b;
}
int run() {
    int result = add(10, 20);
    return result;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var argEdge0, argEdge1 bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeArgOf {
			idx, _ := e.Meta[basetypes.MetaArgIndex].(int)
			if idx == 0 {
				argEdge0 = true
			}
			if idx == 1 {
				argEdge1 = true
			}
		}
	}
	if !argEdge0 {
		t.Fatal("expected EdgeArgOf with arg_index=0 for literal 10")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=1 for literal 20")
	}
}

func TestCDataflow_ReturnStatementProducesValueFlow(t *testing.T) {
	src := []byte(`int identity(int v) {
    return v;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var returnsTo bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow {
			returnsTo = true
			break
		}
	}
	if !returnsTo {
		t.Fatal("expected EdgeValueFlow from identity return value to owner")
	}
}

func TestCDataflow_FlowFromParamToLocal(t *testing.T) {
	src := []byte(`void run(int input) {
    int x = input;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'x' not found")
	}
	var fromParam bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			for _, n := range result.Nodes {
				if n.ID == e.From && n.Kind == basetypes.KindParam {
					fromParam = true
				}
			}
		}
	}
	if !fromParam {
		t.Fatal("expected EdgeValueFlow from param 'input' to local x")
	}
}

func TestCDataflow_CallReturnsToLocal(t *testing.T) {
	src := []byte(`char* greet() {
    return "hello";
}
void run() {
    char* msg = greet();
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "msg" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'msg' not found")
	}
	var returnsTo bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturnsTo && e.To == localNode.ID {
			returnsTo = true
			break
		}
	}
	if !returnsTo {
		t.Fatal("expected EdgeReturnsTo from greet() to local msg")
	}
}
