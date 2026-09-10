package javascript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

var testZero = basetypes.ExactArity(0)

func TestExtractFunction(t *testing.T) {
	src := []byte(`function add(a, b) {
    return a + b;
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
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
}

func TestExtractFunctionParameterRanges(t *testing.T) {
	src := []byte(`function optional(a, b = 1) {}
function variadic(a, ...rest) {}
`)
	result, err := NewJavaScriptExtractor().Extract("ranges.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"optional": "1..2", "variadic": "1..*"}
	for name, expected := range want {
		var found *basetypes.Node
		for _, node := range result.Nodes {
			if node != nil && node.Kind == basetypes.KindFunction && node.Name == name {
				found = node
				break
			}
		}
		if found == nil || found.ArgCount == nil || found.ArgCount.String() != expected {
			t.Fatalf("%s ArgCount = %#v, want %s", name, found, expected)
		}
	}
}

func TestExtractRequireAlias(t *testing.T) {
	src := []byte(`const fs = require("fs");
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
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
	result, err := extractor.Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSImportBindingFact(t, result.ImportBindingFacts, "./lib", "bar", "foo")
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports && e.Alias == "bar" {
			toNode := basetypes.ToNodeFromID(e.To)
			if toNode.Name != "foo" {
				t.Fatalf("expected imported name foo, got %q", toNode.Name)
			}
			if e.Meta[basetypes.MetaImportedName] != "foo" {
				t.Fatalf("expected imported_name foo, got %#v", e.Meta[basetypes.MetaImportedName])
			}
			return
		}
	}
	t.Fatal("expected named import alias edge 'bar' not found")
}

func TestExtractImportedCallCarriesExactBinding(t *testing.T) {
	src := []byte(`import { run as execute } from "./lib";
function handler() {
    execute();
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaImportPath] != "./lib" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.PkgName != "./lib" || target.Name != "run" {
			t.Fatalf("imported call = target=%#v edge=%#v", target, edge)
		}
		return
	}
	t.Fatal("expected imported call edge")
}

func TestExtractDynamicImportedCallCarriesExactBinding(t *testing.T) {
	src := []byte(`import * as api from "./lib";
function handler() {
    api["run"]();
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		fact := dynamicdispatch.FactFromEdge(edge)
		if edge.Kind != basetypes.EdgeCalls || fact.Key != "run" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.IsResolved || target.PkgName != "./lib" || target.Method != "run" || target.ImportType != basetypes.ImportTypeModule {
			t.Fatalf("dynamic target = %#v", target)
		}
		if edge.Meta[basetypes.MetaImportPath] != "./lib" || edge.Meta[basetypes.MetaImportLocalName] != "api" {
			t.Fatalf("dynamic import metadata = %#v", edge.Meta)
		}
		return
	}
	t.Fatal("expected dynamic imported call edge")
}

// assertJSImportBindingFact verifies the parser-owned structured binding fact.
func assertJSImportBindingFact(t *testing.T, facts []basetypes.ImportBindingFact, path, alias, imported string) {
	t.Helper()
	for _, fact := range facts {
		if fact.ImportPath == path && fact.LocalName == alias && fact.ImportedName == imported {
			return
		}
	}
	t.Fatalf("expected import binding %s -> %s for %s", alias, imported, path)
}

func TestExtractDynamicImportBindingFacts(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("src/main.js", []byte("import('./literal.js'); import(moduleName);"), nil)
	if err != nil {
		t.Fatal(err)
	}
	var literal, expression bool
	for _, fact := range result.ImportBindingFacts {
		if fact.BindingKind != basetypes.ImportBindingKindDynamic {
			continue
		}
		literal = literal || fact.ImportPath == "./literal.js"
		expression = expression || (fact.RawImportPath == "moduleName" && fact.ImportPath == "")
	}
	if !literal || !expression {
		t.Fatalf("dynamic import bindings = %+v", result.ImportBindingFacts)
	}
}

func TestExtractNamespaceImportAlias(t *testing.T) {
	src := []byte(`import * as ns from "./lib";
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports && e.Alias == "ns" {
			toNode := basetypes.ToNodeFromID(e.To)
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
	result, err := extractor.Extract("test.js", src, nil)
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
	result, err := extractor.Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var sawFunctionCall bool
	var sawMethodCall bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		toNode := basetypes.ToNodeFromID(edge.To)
		argCount := edge.ArgCount
		if argCount == nil {
			argCount = toNode.ArgCount
		}
		if argCount == nil || !argCount.Contains(2) {
			continue
		}
		if toNode.Name == "add" && toNode.NodeKind == basetypes.KindFunction {
			sawFunctionCall = true
		}
		if toNode.Method == "add" || (toNode.NodeKind == basetypes.KindMethod && toNode.Name == "add") || strings.HasSuffix(toNode.Name, ".add") {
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

func TestExtractSpreadCallLeavesArgCountUnknown(t *testing.T) {
	src := []byte(`function run(args) {
    target(...args);
}
`)
	result, err := NewJavaScriptExtractor().Extract("spread.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		toNode := basetypes.ToNodeFromID(edge.To)
		if toNode.Name == "target" {
			if edge.ArgCount != nil || toNode.ArgCount != nil {
				t.Fatalf("spread call ArgCount = edge:%v target:%v, want unknown", edge.ArgCount, toNode.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected spread call edge")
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
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	classID := basetypes.ToNode{
		FilePath:   "test.js",
		Name:       "Point",
		NodeKind:   basetypes.KindType,
		StartLine:  1,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		Language:   basetypes.LanguageJavaScript,
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	typeIDStr := classID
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
		if edge.Kind == basetypes.EdgeMemberOf && edge.To == typeIDStr {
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
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.ToNode{
		FilePath:   "test.js",
		Name:       "run",
		NodeKind:   basetypes.KindFunction,
		StartLine:  5,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		Language:   basetypes.LanguageJavaScript,
		ArgCount:   &testZero,
		IsResolved: true,
	}.ToNodeID()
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

func TestExtractPropReadEdge(t *testing.T) {
	src := []byte(`class Point {
    x = 0;
}

function run() {
    const p = new Point();
    const val = p.x;
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.ToNode{
		FilePath:   "test.js",
		Name:       "run",
		NodeKind:   basetypes.KindFunction,
		StartLine:  5,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		Language:   basetypes.LanguageJavaScript,
		ArgCount:   &testZero,
		IsResolved: true,
	}.ToNodeID()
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
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.ToNode{
		FilePath:   "test.js",
		Name:       "run",
		NodeKind:   basetypes.KindFunction,
		StartLine:  5,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		Language:   basetypes.LanguageJavaScript,
		ArgCount:   &testZero,
		IsResolved: true,
	}.ToNodeID()
	t.Logf("callerID: %s", callerID)
	var found bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeInstantiates && edge.From == callerID {
			found = true
			to := edge.To
			if !containsIgnoreNodeID(to, "User") {
				t.Fatalf("expected EdgeInstantiates to User, got %s", to)
			}
			if edge.ArgCount == nil || !edge.ArgCount.Contains(1) {
				t.Fatalf("expected ArgCount 1, got %#v", edge.ArgCount)
			}
			if edge.Meta == nil || edge.Meta[basetypes.MetaIsConstructor] != true {
				t.Fatalf("expected is_constructor meta on new edge")
			}
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeInstantiates from run to User constructor via new")
	}
}

func TestJSConstructorNoArgs(t *testing.T) {
	src := []byte(`class Config {}

function load() {
    new Config();
}
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	callerID := basetypes.ToNode{
		FilePath:   "test.js",
		Name:       "load",
		NodeKind:   basetypes.KindFunction,
		StartLine:  3,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		Language:   basetypes.LanguageJavaScript,
		ArgCount:   &testZero,
		IsResolved: true,
	}.ToNodeID()
	var found bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeInstantiates && edge.From == callerID {
			found = true
			if edge.ArgCount == nil || !edge.ArgCount.Contains(0) {
				t.Fatalf("expected ArgCount 0, got %#v", edge.ArgCount)
			}
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeInstantiates for new Config() with zero args")
	}
}

func containsIgnoreNodeID(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestExtractJSReExport(t *testing.T) {
	src := []byte(`export { version } from './constants.js';
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var reexportCount int
	for _, e := range result.Edges {
		switch e.Kind {
		case basetypes.EdgeReExports:
			reexportCount++
			if e.Alias != "version" {
				t.Fatalf("re-export alias = %q, want version", e.Alias)
			}
			if got, _ := e.Meta[basetypes.MetaImportedName].(string); got != "version" {
				t.Fatalf("re-export imported name = %q, want version", got)
			}
		case basetypes.EdgeImports:
			t.Fatal("re-export must not emit EdgeImports")
		}
	}
	if reexportCount != 1 {
		t.Fatalf("expected exactly 1 re-export edge, got %d", reexportCount)
	}
}

func TestExtractJSNamespaceReExportRemainsStructured(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("test.js", []byte(`export * as api from './api.js';
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReExports {
			continue
		}
		if edge.Alias != "api" || edge.Meta[basetypes.MetaImportedName] != "*" {
			t.Fatalf("namespace re-export = %+v", edge)
		}
		return
	}
	t.Fatal("namespace re-export edge not found")
}

func TestExtractAnonymousArrowFunction(t *testing.T) {
	src := []byte(`const result = [1, 2, 3].map(x => x * 2);
`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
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
