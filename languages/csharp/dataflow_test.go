package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSDataflow_LocalVarWithInitValueFlow(t *testing.T) {
	src := []byte(`public class Test {
    public void Run() {
        int x = 42;
    }
}`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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

func TestCSDataflow_AssignmentValueFlow(t *testing.T) {
	src := []byte(`public class Test {
    public void Run() {
        int x = 1;
        x = 42;
    }
}`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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

func TestCSDataflow_CallArgEdge(t *testing.T) {
	src := []byte(`public class Test {
    public int Add(int a, int b) {
        return a + b;
    }
    public void Run() {
        int result = Add(10, 20);
    }
}`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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

func TestCSDataflow_ReturnStatementProducesValueFlow(t *testing.T) {
	src := []byte(`public class Test {
    public int Identity(int v) {
        return v;
    }
}`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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
		t.Fatal("expected EdgeValueFlow from return value to Identity")
	}
}

func TestCSDataflow_FlowFromParamToLocal(t *testing.T) {
	src := []byte(`public class Test {
    public void Run(int input) {
        int x = input;
    }
}`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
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

func TestCSDataflow_ExistingFieldReadWriteStillWorks(t *testing.T) {
	src := []byte(`public class User {
    private string name;
    public string GetName() {
        return this.name;
    }
    public void SetName(string n) {
        this.name = n;
    }
}`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}
	var read, write bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads && e.To == fieldNode.ID {
			read = true
		}
		if e.Kind == basetypes.EdgeWrites && e.To == fieldNode.ID {
			write = true
		}
	}
	if !read {
		t.Fatal("expected EdgeReads to name field (existing pass still works)")
	}
	if !write {
		t.Fatal("expected EdgeWrites to name field (existing pass still works)")
	}
}
