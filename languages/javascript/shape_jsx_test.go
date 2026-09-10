package javascript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFunctionShapeParams(t *testing.T) {
	src := []byte(`function add(a, b) {
    return a + b;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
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
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(2) {
		t.Fatalf("expected arg count 2, got %#v", funcNode.ArgCount)
	}
	params, ok := funcNode.Meta[basetypes.MetaParams]
	if !ok {
		t.Fatal("expected params in function meta")
	}
	paramList, ok := params.([]string)
	if !ok || len(paramList) != 2 {
		t.Fatalf("expected 2 params, got %#v", paramList)
	}
	if paramList[0] != "a" || paramList[1] != "b" {
		t.Fatalf("expected params [a b], got %v", paramList)
	}
}

func TestExtractMethodShapeParams(t *testing.T) {
	src := []byte(`class Calculator {
    add(a, b) {
        return a + b;
    }
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'add' not found")
	}
	if methodNode.ArgCount == nil || !methodNode.ArgCount.Contains(2) {
		t.Fatalf("expected method arg count 2, got %#v", methodNode.ArgCount)
	}
	params, ok := methodNode.Meta[basetypes.MetaParams]
	if !ok {
		t.Fatal("expected params in method meta")
	}
	paramList, ok := params.([]string)
	if !ok || len(paramList) != 2 {
		t.Fatalf("expected 2 params, got %#v", paramList)
	}
	if paramList[0] != "a" || paramList[1] != "b" {
		t.Fatalf("expected params [a b], got %v", paramList)
	}
}

func TestExtractArrowFunctionShapeParams(t *testing.T) {
	src := []byte(`const add = (a, b) => a + b;
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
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
		t.Fatal("expected arrow function node 'add' not found")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(2) {
		t.Fatalf("expected arrow arg count 2, got %#v", funcNode.ArgCount)
	}
	params, ok := funcNode.Meta[basetypes.MetaParams]
	if !ok {
		t.Fatal("expected params in arrow function meta")
	}
	paramList, ok := params.([]string)
	if !ok || len(paramList) != 2 {
		t.Fatalf("expected 2 params, got %#v", paramList)
	}
	if paramList[0] != "a" || paramList[1] != "b" {
		t.Fatalf("expected params [a b], got %v", paramList)
	}
}

func TestExtractFunctionShapeReturnType(t *testing.T) {
	src := []byte(`function add(a, b) {
    return a + b;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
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
	// JS functions do not have static return type annotations, so return_type should not exist
	if _, ok := funcNode.Meta[basetypes.MetaReturnType]; ok {
		t.Fatal("expected no return_type in JS function meta (no type annotation)")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeTypedAs || edge.Kind == basetypes.EdgeReturns {
			t.Fatalf("untyped JavaScript signature emitted declaration type edge: %#v", edge)
		}
	}
}

func TestExtractFunctionShapeNoParams(t *testing.T) {
	src := []byte(`function ping() {
    return 0;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "ping" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'ping' not found")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(0) {
		t.Fatalf("expected arg count 0, got %#v", funcNode.ArgCount)
	}
	if _, ok := funcNode.Meta[basetypes.MetaParams]; ok {
		t.Fatal("expected no params in meta for zero-arg function")
	}
}

// TestJSXRenderEdges tests JSX render edges
func TestJSXRenderEdges(t *testing.T) {
	src := []byte(`function App() {
  return <div><Header /><Main /></div>;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasHeader, hasMain bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			to := e.To
			if strings.Contains(to, "Header") {
				hasHeader = true
			}
			if strings.Contains(to, "Main") {
				hasMain = true
			}
		}
	}
	if !hasHeader {
		t.Fatal("expected EdgeRendersChild for Header component")
	}
	if !hasMain {
		t.Fatal("expected EdgeRendersChild for Main component")
	}
}

// TestJSXRenderSelfClosing tests self-closing JSX component rendering
func TestJSXRenderSelfClosing(t *testing.T) {
	src := []byte(`function Page() {
  return <div><User name="alice" /></div>;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasUser bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			to := e.To
			if strings.Contains(to, "User") {
				hasUser = true
			}
		}
	}
	if !hasUser {
		t.Fatal("expected EdgeRendersChild for User component in self-closing tag")
	}
}

// TestJSXNoNativeElements tests that native HTML elements do not generate rendering edges
func TestJSXNoNativeElements(t *testing.T) {
	src := []byte(`function App() {
  return <div><span>hello</span></div>;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			t.Fatalf("expected no EdgeRendersChild for native elements, got %s", e.To)
		}
	}
}

// TestJSXComponentMethod Tests JSX rendering in class methods
func TestJSXComponentMethod(t *testing.T) {
	src := []byte(`class App {
  render() {
    return <Button label="click" />;
  }
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var hasButton bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			to := e.To
			if strings.Contains(to, "Button") {
				hasButton = true
			}
		}
	}
	if !hasButton {
		t.Fatal("expected EdgeRendersChild for Button in class render method")
	}
}
