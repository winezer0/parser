package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestFunctionNode 测试函数节点提取
func TestFunctionNode(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantName string
		wantArgs int
	}{
		{
			name:     "simple function",
			src:      "def add(a, b):\n    return a + b\n",
			wantName: "add",
			wantArgs: 2,
		},
		{
			name:     "function with type annotations",
			src:      "def greet(name: str) -> str:\n    return f\"Hello, {name}!\"\n",
			wantName: "greet",
			wantArgs: 1,
		},
		{
			name:     "function with default args",
			src:      "def configure(url: str, port: int = 8080) -> str:\n    return url\n",
			wantName: "configure",
			wantArgs: 2,
		},
		{
			name:     "function no args",
			src:      "def ping() -> bool:\n    return True\n",
			wantName: "ping",
			wantArgs: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewPythonExtractor()
			result, err := extractor.Extract("test.py", []byte(tt.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindFunction && n.Name == tt.wantName {
					found = true
					if n.ArgCount == nil || *n.ArgCount != tt.wantArgs {
						t.Fatalf("expected arg count %d, got %#v", tt.wantArgs, n.ArgCount)
					}
					break
				}
			}
			if !found {
				t.Fatalf("expected function node '%s' not found", tt.wantName)
			}
		})
	}
}

// TestClassNode 测试类节点提取
func TestClassNode(t *testing.T) {
	src := []byte(`class MyClass:
    pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "MyClass" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected class node 'MyClass' not found")
	}
}

// TestMethodNode 测试方法节点提取
func TestMethodNode(t *testing.T) {
	src := []byte(`class Runner:
    def run(self, cmd: str) -> str:
        return cmd
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "run" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'run' not found")
	}
	if methodNode.Meta == nil || methodNode.Meta[basetypes.MetaReceiver] != "Runner" {
		t.Fatalf("expected receiver 'Runner', got %#v", methodNode.Meta)
	}
	// self 不计入 ArgCount
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 1 {
		t.Fatalf("expected arg count 1 (self excluded), got %#v", methodNode.ArgCount)
	}
}

// TestClassInheritance 测试类继承边
func TestClassInheritance(t *testing.T) {
	src := []byte(`from .base import Base

class Child(Base):
    pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var foundExtends bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeExtends {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "Base" {
				foundExtends = true
				break
			}
		}
	}
	if !foundExtends {
		t.Fatal("expected extends edge to 'Base' not found")
	}
}

// TestVariableNode 测试顶层变量声明节点
func TestVariableNode(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "top level var",
			src:  "APP_NAME = 'test'\n",
			want: "APP_NAME",
		},
		{
			name: "typed annotation var",
			src:  "version: int = 1\n",
			want: "version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewPythonExtractor()
			result, err := extractor.Extract("test.py", []byte(tt.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindVariable && n.Name == tt.want {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected variable node '%s' not found", tt.want)
			}
		})
	}
}

// TestDefinesEdge 测试函数定义的 defines 边
func TestDefinesEdge(t *testing.T) {
	src := []byte(`def foo():
    pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "foo" {
			funcID = n.ID
			break
		}
	}
	if funcID == "" {
		t.Fatal("expected function node 'foo'")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeDefines && e.To == funcID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected defines edge for 'foo' not found")
	}
}

// TestMemberOfEdge 测试方法 member_of 边
func TestMemberOfEdge(t *testing.T) {
	src := []byte(`class Calc:
    def add(self, a: int, b: int) -> int:
        return a + b
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			methodID = n.ID
			break
		}
	}
	if methodID == "" {
		t.Fatal("expected method node 'add'")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == methodID {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "Calc" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected member_of edge from 'add' to 'Calc' not found")
	}
}

// TestLambda 测试 lambda 表达式
func TestLambda(t *testing.T) {
	src := []byte(`def maker():
    fn = lambda x: x * 2
    return fn
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureCount int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureCount++
		}
	}
	if closureCount == 0 {
		t.Fatal("expected at least 1 closure node for lambda")
	}
}

// TestDocstring 测试文档提取
func TestDocstring(t *testing.T) {
	src := []byte(`def documented():
    """This function has a docstring."""
    pass
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "documented" {
			if n.Meta == nil {
				t.Fatal("expected meta on function node")
			}
			return
		}
	}
	t.Fatal("expected function node 'documented' not found")
}
