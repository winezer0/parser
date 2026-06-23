package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestParamOfEdge 测试参数 param_of 边
func TestParamOfEdge(t *testing.T) {
	src := []byte(`def greet(name: str, age: int) -> str:
    return f"{name} is {age}"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}
	var funcID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "greet" {
			funcID = n.ID
			break
		}
	}
	if funcID == "" {
		t.Fatal("expected function node 'greet'")
	}
	paramCount := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeParamOf && e.To == funcID {
			paramCount++
		}
	}
	if paramCount != 2 {
		t.Fatalf("expected 2 param_of edges for 'greet', got %d", paramCount)
	}
}

// TestTypedAsEdge 测试参数类型标注 typed_as 边
func TestTypedAsEdge(t *testing.T) {
	src := []byte(`def add(a: int, b: float) -> str:
    return str(a + b)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}
	typedAsCount := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs {
			typedAsCount++
		}
	}
	if typedAsCount < 2 {
		t.Fatalf("expected at least 2 typed_as edges, got %d", typedAsCount)
	}
}

// TestReturnsEdge 测试返回值类型 returns 边
func TestReturnsEdge(t *testing.T) {
	src := []byte(`from typing import Dict

def lookup(key: str) -> Dict[str, str]:
    return {}
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}
	var funcID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "lookup" {
			funcID = n.ID
			break
		}
	}
	if funcID == "" {
		t.Fatal("expected function node 'lookup'")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturns && e.From == funcID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected returns edge on 'lookup' not found")
	}
}

// TestMethodParamEdges 测试方法参数和返回类型边
func TestMethodParamEdges(t *testing.T) {
	src := []byte(`from typing import Dict

class Service:
    def run(self, cmd: str) -> Dict[str, str]:
        return {}
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}
	var methodID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "run" {
			methodID = n.ID
			break
		}
	}
	if methodID == "" {
		t.Fatal("expected method node 'run'")
	}
	var hasParamOf bool
	var hasReturns bool
	var hasTypedAs bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeParamOf && e.To == methodID {
			hasParamOf = true
		}
		if e.Kind == basetypes.EdgeReturns && e.From == methodID {
			hasReturns = true
		}
		if e.Kind == basetypes.EdgeTypedAs {
			hasTypedAs = true
		}
	}
	if !hasParamOf {
		t.Error("expected param_of edge on method 'run'")
	}
	if !hasReturns {
		t.Error("expected returns edge on method 'run'")
	}
	if !hasTypedAs {
		t.Error("expected typed_as edge for method params")
	}
}

// TestThrowsEdge 测试异常抛出边
func TestThrowsEdge(t *testing.T) {
	src := []byte(`def divide(a: int, b: int) -> float:
    if b == 0:
        raise ValueError("zero")
    return a / b
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}
	var funcID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "divide" {
			funcID = n.ID
			break
		}
	}
	if funcID == "" {
		t.Fatal("expected function node 'divide'")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeThrows {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "ValueError" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected throws edge to 'ValueError' not found")
	}
}

// TestVisibility 测试可见性推断
func TestVisibility(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantPub  bool
		wantPriv bool
	}{
		{
			name:    "public function",
			src:     "def PublicFunc():\n    pass\n",
			wantPub: true,
		},
		{
			name:     "private function",
			src:      "def _private_func():\n    pass\n",
			wantPriv: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewPythonExtractor()
			result, err := extractor.Extract("test.py", []byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindFunction || n.Kind == basetypes.KindMethod {
					if n.Meta == nil {
						continue
					}
					vis, _ := n.Meta[basetypes.MetaVisibility].(string)
					if tt.wantPub && vis == "public" {
						return
					}
					if tt.wantPriv && vis == "private" {
						return
					}
				}
			}
			if tt.wantPub {
				t.Fatal("expected public visibility")
			}
			if tt.wantPriv {
				t.Fatal("expected private visibility")
			}
		})
	}
}

// TestMultiReturnType 测试联合返回类型
func TestMultiReturnType(t *testing.T) {
	src := []byte(`from typing import Optional

def find(key: str) -> Optional[str]:
    return None
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src)
	if err != nil {
		t.Fatal(err)
	}
	var funcID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "find" {
			funcID = n.ID
			break
		}
	}
	if funcID == "" {
		t.Fatal("expected function node 'find'")
	}
}
