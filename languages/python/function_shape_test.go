package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestParamOfEdge tests the param_of edge for parameters.
func TestParamOfEdge(t *testing.T) {
	src := []byte(`def greet(name: str, age: int) -> str:
    return f"{name} is {age}"
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcID string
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

// TestTypedAsEdge tests the typed_as edge for parameter type annotations.
func TestTypedAsEdge(t *testing.T) {
	src := []byte(`def add(a: int, b: float) -> str:
    return str(a + b)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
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

// TestReturnsEdge tests the returns edge for return value types.
func TestReturnsEdge(t *testing.T) {
	src := []byte(`from typing import Dict

def lookup(key: str) -> Dict[str, str]:
    return {}
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcID string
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

// TestMethodParamEdges tests method parameter and return type edges.
func TestMethodParamEdges(t *testing.T) {
	src := []byte(`from typing import Dict

class Service:
    def run(self, cmd: str) -> Dict[str, str]:
        return {}
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var methodID string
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

// TestThrowsEdge tests exception throw edges.
func TestThrowsEdge(t *testing.T) {
	src := []byte(`def divide(a: int, b: int) -> float:
    if b == 0:
        raise ValueError("zero")
    return a / b
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcID string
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
			toNode := basetypes.ToNodeFromID(e.To)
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

// TestVisibility tests visibility inference.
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
			result, err := extractor.Extract("test.py", []byte(tt.src), nil)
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

// TestMultiReturnType tests union return types.
func TestMultiReturnType(t *testing.T) {
	src := []byte(`from typing import Optional

def find(key: str) -> Optional[str]:
    return None
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcID string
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
