package javascript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFunction(t *testing.T) {
	src := []byte(`function add(a, b) {
    return a + b;
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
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
		t.Fatalf("expected arg count 2, got %#v", funcNode.ArgCount)
	}
}

func TestExtractRequireAlias(t *testing.T) {
	src := []byte(`const fs = require("fs");
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}
	var importNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport && n.Name == "fs" {
			importNode = n
			break
		}
	}
	if importNode == nil {
		t.Fatal("expected import node not found")
	}
	if importNode.Meta[basetypes.MetaAlias] != "fs" {
		t.Fatalf("expected alias fs, got %v", importNode.Meta[basetypes.MetaAlias])
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports && e.Alias == "fs" {
			return
		}
	}
	t.Fatal("expected import edge alias fs not found")
}

func TestExtractNamedImportAlias(t *testing.T) {
	src := []byte(`import { foo as bar } from "./lib";
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports && e.Alias == "bar" {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name != "foo" {
				t.Fatalf("expected imported name foo, got %q", toNode.Name)
			}
			return
		}
	}
	t.Fatal("expected named import alias edge 'bar' not found")
}

func TestExtractNamespaceImportAlias(t *testing.T) {
	src := []byte(`import * as ns from "./lib";
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports && e.Alias == "ns" {
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name != "*" {
				t.Fatalf("expected imported name *, got %q", toNode.Name)
			}
			return
		}
	}
	t.Fatal("expected namespace import alias edge 'ns' not found")
}

func TestExtractMethod(t *testing.T) {
	src := []byte(`class Calculator {
    add(a, b) {
        return a + b;
    }
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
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
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 2 {
		t.Fatalf("expected method arg count 2, got %#v", methodNode.ArgCount)
	}
}

func TestExtractCallEdgeArgCount(t *testing.T) {
	src := []byte(`function add(a, b) {
    return a + b;
}

class Calculator {
    add(a, b) {
        return a + b;
    }
}

function run() {
    add(1, 2);
    const calculator = new Calculator();
    calculator.add(3, 4);
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}
	var sawFunctionCall bool
	var sawMethodCall bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.ArgCount == nil || *edge.ArgCount != 2 {
			continue
		}
		toNode := basetypes.ParseToNode(edge.To)
		if toNode.Name == "add" && toNode.NodeKind == basetypes.KindFunction {
			sawFunctionCall = true
		}
		if toNode.Method == "add" || (toNode.NodeKind == basetypes.KindMethod && toNode.Method == "add") {
			sawMethodCall = true
		}
	}
	if !sawFunctionCall {
		t.Fatal("expected function call edge arg count 2")
	}
	if !sawMethodCall {
		t.Fatal("expected method call edge arg count 2")
	}
}

func TestLanguage(t *testing.T) {
	extractor := NewJavaScriptExtractor()
	if extractor.Language() != "javascript" {
		t.Errorf("expected language 'javascript', got %s", extractor.Language())
	}
}

func TestExtensions(t *testing.T) {
	extractor := NewJavaScriptExtractor()
	exts := extractor.Extensions()
	if len(exts) != 6 {
		t.Errorf("expected 6 extensions, got %d", len(exts))
	}
}

func TestExtractFieldNodeAndMemberOfEdge(t *testing.T) {
	src := []byte(`class Point {
    x = 0;
    y = 0;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}

	classID := basetypes.BuildNodeID("test.js", 1, 0, basetypes.KindType, "Point")
	typeIDStr := string(classID)
	fieldNames := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField {
			fieldNames[node.Name] = true
			if node.Meta[basetypes.MetaReceiver] != "Point" {
				t.Fatalf("expected field receiver Point, got %#v", node.Meta[basetypes.MetaReceiver])
			}
		}
	}
	if !fieldNames["x"] {
		t.Fatal("expected field node x not found")
	}
	if !fieldNames["y"] {
		t.Fatal("expected field node y not found")
	}
	var memberOfCount int
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && string(edge.To) == typeIDStr {
			memberOfCount++
		}
	}
	if memberOfCount < 2 {
		t.Fatalf("expected at least 2 member_of edges, got %d", memberOfCount)
	}
}

func TestExtractPropWriteEdge(t *testing.T) {
	src := []byte(`class Point {
    x = 0;
}

function run() {
    const p = new Point();
    p.x = 10;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.BuildNodeID("test.js", 5, 0, basetypes.KindFunction, "run")
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.From == callerID {
			if edge.Meta[basetypes.MetaReceiverType] != "Point" {
				t.Fatalf("expected receiver_type Point, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected write edge from run to Point.x")
}

func TestExtractFunctionShapeParams(t *testing.T) {
	src := []byte(`function add(a, b) {
    return a + b;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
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
		t.Fatalf("expected arg count 2, got %#v", funcNode.ArgCount)
	}
	params, ok := funcNode.Meta["params"]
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
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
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
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 2 {
		t.Fatalf("expected method arg count 2, got %#v", methodNode.ArgCount)
	}
	params, ok := methodNode.Meta["params"]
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
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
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
	if funcNode.ArgCount == nil || *funcNode.ArgCount != 2 {
		t.Fatalf("expected arrow arg count 2, got %#v", funcNode.ArgCount)
	}
	params, ok := funcNode.Meta["params"]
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
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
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
	// JS 函数无静态返回类型注解，所以 return_type 不应存在
	if _, ok := funcNode.Meta["return_type"]; ok {
		t.Fatal("expected no return_type in JS function meta (no type annotation)")
	}
}

func TestExtractFunctionShapeNoParams(t *testing.T) {
	src := []byte(`function ping() {
    return 0;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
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
	if funcNode.ArgCount == nil || *funcNode.ArgCount != 0 {
		t.Fatalf("expected arg count 0, got %#v", funcNode.ArgCount)
	}
	if _, ok := funcNode.Meta["params"]; ok {
		t.Fatal("expected no params in meta for zero-arg function")
	}
}

func TestExtractPropReadEdge(t *testing.T) {
	src := []byte(`class Point {
    x = 0;
}

function run() {
    const p = new Point();
    const val = p.x;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.BuildNodeID("test.js", 5, 0, basetypes.KindFunction, "run")
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == callerID {
			if edge.Meta[basetypes.MetaReceiverType] != "Point" {
				t.Fatalf("expected receiver_type Point, got %#v", edge.Meta[basetypes.MetaReceiverType])
			}
			return
		}
	}
	t.Fatal("expected read edge from run to Point.x")
}

func TestJSConstructorCall(t *testing.T) {
	src := []byte(`class User {
    constructor(name) { this.name = name; }
}

function run() {
    new User("alice");
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.BuildNodeID("test.js", 5, 0, basetypes.KindFunction, "run")
	t.Logf("callerID: %s", callerID)
	var found bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerID {
			found = true
			to := string(edge.To)
			if !containsIgnoreNodeID(to, "User") {
				t.Fatalf("expected EdgeCalls to User, got %s", to)
			}
			if edge.ArgCount == nil || *edge.ArgCount != 1 {
				t.Fatalf("expected ArgCount 1, got %#v", edge.ArgCount)
			}
			if edge.Meta == nil || edge.Meta["is_constructor"] != true {
				t.Fatalf("expected is_constructor meta on new edge")
			}
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls from run to User constructor via new")
	}
}

func TestJSConstructorNoArgs(t *testing.T) {
	src := []byte(`class Config {}

function load() {
    new Config();
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.BuildNodeID("test.js", 3, 0, basetypes.KindFunction, "load")
	var found bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerID {
			found = true
			if edge.ArgCount == nil || *edge.ArgCount != 0 {
				t.Fatalf("expected ArgCount 0, got %#v", edge.ArgCount)
			}
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls for new Config() with zero args")
	}
}

func containsIgnoreNodeID(s, substr string) bool {
	return strings.Contains(s, substr)
}

// TestJSXRenderEdges 测试 JSX 渲染边
func TestJSXRenderEdges(t *testing.T) {
	src := []byte(`function App() {
  return <div><Header /><Main /></div>;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasHeader, hasMain bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			to := string(e.To)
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

// TestJSXRenderSelfClosing 测试自闭合 JSX 组件渲染
func TestJSXRenderSelfClosing(t *testing.T) {
	src := []byte(`function Page() {
  return <div><User name="alice" /></div>;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasUser bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			to := string(e.To)
			if strings.Contains(to, "User") {
				hasUser = true
			}
		}
	}
	if !hasUser {
		t.Fatal("expected EdgeRendersChild for User component in self-closing tag")
	}
}

// TestJSXNoNativeElements 测试原生 HTML 元素不生成渲染边
func TestJSXNoNativeElements(t *testing.T) {
	src := []byte(`function App() {
  return <div><span>hello</span></div>;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			t.Fatalf("expected no EdgeRendersChild for native elements, got %s", e.To)
		}
	}
}

// TestJSXComponentMethod 测试类方法中的 JSX 渲染
func TestJSXComponentMethod(t *testing.T) {
	src := []byte(`class App {
  render() {
    return <Button label="click" />;
  }
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.jsx", src)
	if err != nil {
		t.Fatal(err)
	}
	var hasButton bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeRendersChild {
			to := string(e.To)
			if strings.Contains(to, "Button") {
				hasButton = true
			}
		}
	}
	if !hasButton {
		t.Fatal("expected EdgeRendersChild for Button in class render method")
	}
}

func TestExtractJSReExport(t *testing.T) {
	src := []byte(`export { version } from './constants.js';
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}

	var importCount int
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports {
			importCount++
		}
	}
	if importCount < 1 {
		t.Fatal("expected at least 1 import edge for re-export")
	}
}

func TestExtractAnonymousArrowFunction(t *testing.T) {
	src := []byte(`const result = [1, 2, 3].map(x => x * 2);
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src)
	if err != nil {
		t.Fatal(err)
	}

	var callEdgeCount int
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			callEdgeCount++
		}
	}
	if callEdgeCount < 1 {
		t.Fatal("expected at least 1 call edge for map()")
	}
}
