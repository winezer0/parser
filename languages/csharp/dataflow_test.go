package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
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
	locals := map[int]*basetypes.Node{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "x" {
			locals[node.StartLine] = node
		}
	}
	for line, expected := range map[int]string{3: "1", 4: "42"} {
		node := locals[line]
		if node == nil {
			t.Fatalf("missing assignment version at line %d", line)
		}
		var values []string
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.To == node.ID {
				values = append(values, basetypes.ToNodeFromID(edge.From).Name)
			}
		}
		if len(values) != 1 || values[0] != expected {
			t.Fatalf("assignment line %d values=%v, want [%s]", line, values, expected)
		}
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
			if idx == 1 {
				argEdge0 = true
			}
			if idx == 2 {
				argEdge1 = true
			}
		}
	}
	if !argEdge0 {
		t.Fatal("expected EdgeArgOf with arg_index=1 for literal 10")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=2 for literal 20")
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

func TestCSharpChainedCallUsesDeclaredReturnType(t *testing.T) {
	const source = `class Child {
    void Send(int value) {}
}
class Factory {
    Child Create() { return new Child(); }
}
class Use {
    void Run(Factory factory, int value) {
        factory.Create().Send(value);
    }
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewCSharpExtractorWithOptions(tc.options).Extract("chain.cs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, target := "", ""
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindMethod {
					continue
				}
				if node.Name == "Run" {
					owner = node.ID
				}
				if node.Name == "Send" && node.TypeName == "Child" {
					target = node.ID
				}
			}
			if owner == "" || target == "" {
				t.Fatalf("owner=%q target=%q", owner, target)
			}
			seenCall, seenArg := false, false
			for _, edge := range result.Edges {
				if edge.Line != 9 {
					continue
				}
				if edge.Kind == basetypes.EdgeCalls && edge.From == owner && edge.To == target {
					seenCall = true
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.To == target && edge.Meta[basetypes.MetaArgIndex] == 1 {
					seenArg = true
				}
			}
			if !seenCall || !seenArg {
				t.Fatalf("calls=%v arg_of=%v, want Child.Send", seenCall, seenArg)
			}
		})
	}
}
