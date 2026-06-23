package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFunction(t *testing.T) {
	src := []byte(`function add(a: number, b: number): number {
    return a + b;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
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
	params, _ := funcNode.Meta[basetypes.MetaParams].([]string)
	if len(params) != 2 || params[0] != "a" || params[1] != "b" {
		t.Fatalf("expected params [a b], got %#v", funcNode.Meta[basetypes.MetaParams])
	}
	if funcNode.Meta[basetypes.MetaReturnType] != "number" {
		t.Fatalf("expected return_type number, got %#v", funcNode.Meta[basetypes.MetaReturnType])
	}
}

func TestExtractImportAlias(t *testing.T) {
	src := []byte(`import User from "./user";
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	var importNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport && n.Name == "./user" {
			importNode = n
			break
		}
	}
	if importNode == nil {
		t.Fatal("expected import node not found")
	}
	if importNode.Meta[basetypes.MetaAlias] != "User" {
		t.Fatalf("expected alias User, got %v", importNode.Meta[basetypes.MetaAlias])
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports && e.Alias == "User" {
			return
		}
	}
	t.Fatal("expected import edge alias User not found")
}

func TestExtractNamedImportAlias(t *testing.T) {
	src := []byte(`import { foo as bar } from "./lib";
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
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
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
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
    add(a: number, b: number): number {
        return a + b;
    }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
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
		t.Fatalf("expected arg count 2, got %#v", methodNode.ArgCount)
	}
	params, _ := methodNode.Meta[basetypes.MetaParams].([]string)
	if len(params) != 2 || params[0] != "a" || params[1] != "b" {
		t.Fatalf("expected params [a b], got %#v", methodNode.Meta[basetypes.MetaParams])
	}
	if methodNode.Meta[basetypes.MetaReturnType] != "number" {
		t.Fatalf("expected return_type number, got %#v", methodNode.Meta[basetypes.MetaReturnType])
	}
}

func TestExtractArrowFunctionShape(t *testing.T) {
	src := []byte(`const add = (left: number, right: number): number => left + right;
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFunction || n.Name != "add" {
			continue
		}
		params, _ := n.Meta[basetypes.MetaParams].([]string)
		if len(params) != 2 || params[0] != "left" || params[1] != "right" {
			t.Fatalf("expected params [left right], got %#v", n.Meta[basetypes.MetaParams])
		}
		if n.Meta[basetypes.MetaReturnType] != "number" {
			t.Fatalf("expected return_type number, got %#v", n.Meta[basetypes.MetaReturnType])
		}
		return
	}

	t.Fatal("expected arrow function node 'add' not found")
}

func TestExtractStaticMembers(t *testing.T) {
	src := []byte(`class Settings {
    static version: string;
    static getVersion(): string {
        return Settings.version;
    }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	var fieldNode *basetypes.Node
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "version" && n.Meta[basetypes.MetaReceiver] == "Settings" {
			fieldNode = n
		}
		if n.Kind == basetypes.KindMethod && n.Name == "getVersion" && n.Meta[basetypes.MetaReceiver] == "Settings" {
			methodNode = n
		}
	}
	if fieldNode == nil {
		t.Fatal("expected static field node 'version' not found")
	}
	if fieldNode.Meta[basetypes.MetaIsStatic] != true {
		t.Fatalf("expected static field meta, got %#v", fieldNode.Meta)
	}
	if methodNode == nil {
		t.Fatal("expected static method node 'getVersion' not found")
	}
	if methodNode.Meta[basetypes.MetaIsStatic] != true {
		t.Fatalf("expected static method meta, got %#v", methodNode.Meta)
	}
}

func TestExtractTypeAlias(t *testing.T) {
	src := []byte(`type ID = string | number;
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "ID" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'ID' not found")
	}
}

func TestExtractEnum(t *testing.T) {
	src := []byte(`enum Color {
    Red, Green, Blue
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	var enumNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Color" {
			enumNode = n
			break
		}
	}
	if enumNode == nil {
		t.Fatal("expected enum node 'Color' not found")
	}
}

func TestExtractComputedPropertyField(t *testing.T) {
	src := []byte(`class Config {
    ["app.name"]: string;
    ["version"]: number = 1;
    normal: boolean;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldNames := map[string]bool{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fieldNames[n.Name] = true
			if n.Meta[basetypes.MetaReceiver] != "Config" {
				t.Fatalf("expected field receiver Config, got %#v", n.Meta[basetypes.MetaReceiver])
			}
		}
	}
	if !fieldNames["app.name"] {
		t.Fatal("expected computed property field 'app.name' not found")
	}
	if !fieldNames["version"] {
		t.Fatal("expected computed property field 'version' not found")
	}
	if !fieldNames["normal"] {
		t.Fatal("expected regular field 'normal' not found")
	}

	var memberOfCount int
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf {
			memberOfCount++
		}
	}
	if memberOfCount < 3 {
		t.Fatalf("expected at least 3 member_of edges, got %d", memberOfCount)
	}
}

func TestLanguage(t *testing.T) {
	extractor := NewTypeScriptExtractor()
	if extractor.Language() != "typescript" {
		t.Errorf("expected language 'typescript', got %s", extractor.Language())
	}
}

func TestTSConstructorNewCall(t *testing.T) {
	src := []byte(`class User {
    constructor(name: string) {}
}

function run() {
    const u = new User("alice");
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := string(e.To)
			if strings.Contains(to, "User") && e.Meta != nil {
				if isCtor, ok := e.Meta["is_constructor"].(bool); ok && isCtor {
					found = true
					break
				}
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls to User constructor with is_constructor meta")
	}
}

func TestTSConstructorNewNoArgs(t *testing.T) {
	src := []byte(`class Config {}

function load() {
    const cfg = new Config();
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls && e.Meta != nil {
			if isCtor, ok := e.Meta["is_constructor"].(bool); ok && isCtor {
				found = true
				if e.ArgCount == nil || *e.ArgCount != 0 {
					t.Fatalf("expected ArgCount 0, got %#v", e.ArgCount)
				}
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls for new Config() with is_constructor meta")
	}
}

func TestTSClosureNode(t *testing.T) {
	src := []byte(`function outer() {
    const fn = () => 42;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node for arrow function")
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatalf("expected is_closure meta on closure node")
	}
}

func TestTSClosureMemberOf(t *testing.T) {
	src := []byte(`function runner() {
    const fn = () => 1;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureID && strings.Contains(string(e.To), "runner") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected EdgeMemberOf from closure to runner")
	}
}

func TestTSClosureCaptures(t *testing.T) {
	src := []byte(`function outer() {
    const msg = "hello";
    const fn = () => msg;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	var hasCapture bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta["name"].(string); ok && name == "msg" {
				hasCapture = true
			}
		}
	}
	if !hasCapture {
		t.Fatal("expected EdgeCaptures for 'msg' on closure")
	}
}

func TestTSClosureNoCaptureParams(t *testing.T) {
	src := []byte(`function outer() {
    const fn = (s: string) => s;
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta["name"].(string); ok && name == "s" {
				t.Fatalf("parameter 's' should not be captured")
			}
		}
	}
}

func TestTSClosureNoCaptureLocals(t *testing.T) {
	src := []byte(`function outer() {
    const fn = () => {
        const x = 42;
        return x;
    };
}
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src)
	if err != nil {
		t.Fatal(err)
	}
	var closureID basetypes.NodeString
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureID = n.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected KindClosure node")
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCaptures && e.From == closureID {
			if name, ok := e.Meta["name"].(string); ok && name == "x" {
				t.Fatalf("local variable 'x' should not be captured")
			}
		}
	}
}
