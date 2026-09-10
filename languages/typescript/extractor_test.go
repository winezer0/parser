package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

func TestExtractFunction(t *testing.T) {
	src := []byte(`function add(a: number, b: number): number {
    return a + b;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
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
	params, _ := funcNode.Meta[basetypes.MetaParams].([]string)
	if len(params) != 2 || params[0] != "a" || params[1] != "b" {
		t.Fatalf("expected params [a b], got %#v", funcNode.Meta[basetypes.MetaParams])
	}
	if funcNode.Meta[basetypes.MetaReturnType] != "number" {
		t.Fatalf("expected return_type number, got %#v", funcNode.Meta[basetypes.MetaReturnType])
	}
	assertTSTypeShapeTargetKind(t, result.Edges, funcNode.ID, basetypes.EdgeReturns, "number")
	assertTSTypeShapeTargetKind(t, result.Edges, "", basetypes.EdgeTypedAs, "number")
}

func TestExtractImportAlias(t *testing.T) {
	src := []byte(`import User from "./user";
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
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
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertTSImportBindingFact(t, result.ImportBindingFacts, "./lib", "bar", "foo")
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
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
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
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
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

// assertTSImportBindingFact verifies the parser-owned structured binding fact.
func assertTSImportBindingFact(t *testing.T, facts []basetypes.ImportBindingFact, path, alias, imported string) {
	t.Helper()
	for _, fact := range facts {
		if fact.ImportPath == path && fact.LocalName == alias && fact.ImportedName == imported {
			return
		}
	}
	t.Fatalf("expected import binding %s -> %s for %s", alias, imported, path)
}

func TestExtractTypeScriptDynamicImportBindingFacts(t *testing.T) {
	result, err := NewTypeScriptExtractor().Extract("src/main.ts", []byte("import('./literal'); import(moduleName);"), nil)
	if err != nil {
		t.Fatal(err)
	}
	var literal, expression bool
	for _, fact := range result.ImportBindingFacts {
		if fact.BindingKind != basetypes.ImportBindingKindDynamic {
			continue
		}
		literal = literal || fact.ImportPath == "./literal"
		expression = expression || (fact.RawImportPath == "moduleName" && fact.ImportPath == "")
	}
	if !literal || !expression {
		t.Fatalf("dynamic import bindings = %+v", result.ImportBindingFacts)
	}
}

func TestExtractNamespaceImportAlias(t *testing.T) {
	src := []byte(`import * as ns from "./lib";
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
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

func TestExtractReExport(t *testing.T) {
	src := []byte(`export { User } from "./user";
`)
	result, err := NewTypeScriptExtractor().Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var reexportCount int
	for _, edge := range result.Edges {
		switch edge.Kind {
		case basetypes.EdgeReExports:
			reexportCount++
			if edge.Alias != "User" {
				t.Fatalf("re-export alias = %q, want User", edge.Alias)
			}
			if got, _ := edge.Meta[basetypes.MetaImportedName].(string); got != "User" {
				t.Fatalf("re-export imported name = %q, want User", got)
			}
		case basetypes.EdgeImports:
			t.Fatal("re-export must not emit EdgeImports")
		}
	}
	if reexportCount != 1 {
		t.Fatalf("expected exactly 1 re-export edge, got %d", reexportCount)
	}
}

func TestExtractNamespaceReExportRemainsStructured(t *testing.T) {
	result, err := NewTypeScriptExtractor().Extract("test.ts", []byte(`export * as api from "./api";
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

func TestExtractMethod(t *testing.T) {
	src := []byte(`class Calculator {
    add(a: number, b: number): number {
        return a + b;
    }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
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
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var funcID string
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFunction || n.Name != "add" {
			continue
		}
		funcID = n.ID
		params, _ := n.Meta[basetypes.MetaParams].([]string)
		if len(params) != 2 || params[0] != "left" || params[1] != "right" {
			t.Fatalf("expected params [left right], got %#v", n.Meta[basetypes.MetaParams])
		}
		if n.Meta[basetypes.MetaReturnType] != "number" {
			t.Fatalf("expected return_type number, got %#v", n.Meta[basetypes.MetaReturnType])
		}
		break
	}

	if funcID == "" {
		t.Fatal("expected arrow function node 'add' not found")
	}
}

func assertTSTypeShapeTargetKind(t *testing.T, edges []*basetypes.Edge, from string, kind basetypes.EdgeKind, name string) {
	t.Helper()
	for _, edge := range edges {
		if edge == nil || edge.Kind != kind {
			continue
		}
		if from != "" && edge.From != from {
			continue
		}
		if strings.Contains(edge.To, "::[type]::["+name+"]") {
			return
		}
		if strings.Contains(edge.To, "::[function]::["+name+"]") {
			t.Fatalf("%s target %q must use KindType, not KindFunction", kind, edge.To)
		}
	}
	t.Fatalf("expected %s target type %q", kind, name)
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
	result, err := extractor.Extract("test.ts", src, nil)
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
	result, err := extractor.Extract("test.ts", src, nil)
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
	want := map[string]bool{"string": false, "number": false}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeAliases || edge.From != typeNode.ID {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if _, ok := want[name]; ok {
			want[name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Fatalf("type alias ID missing aliases edge to %s; edges=%#v", name, result.Edges)
		}
	}
}

func TestExtractTypeAliasGenericUnionConstraint(t *testing.T) {
	src := []byte(`type Box<T extends string | number = string> = { value: T };
`)
	result, err := NewTypeScriptExtractor().Extract("generic-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var genericID string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindGenericParam && node.Name == "T" {
			genericID = node.ID
			if node.Meta[basetypes.MetaBound] != "string | number" {
				t.Fatalf("generic bound = %#v", node.Meta[basetypes.MetaBound])
			}
		}
	}
	if genericID == "" {
		t.Fatal("expected generic parameter T")
	}
	want := map[string]bool{"string": false, "number": false}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeTypedAs || edge.From != genericID {
			continue
		}
		if _, ok := want[basetypes.ToNodeFromID(edge.To).Name]; ok {
			want[basetypes.ToNodeFromID(edge.To).Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Fatalf("missing generic constraint typed_as edge to %s", name)
		}
	}
}

func TestExtractInterfaceHeritageResolvesSameFileTargets(t *testing.T) {
	src := []byte(`interface Base {
    id: string;
}
interface Timestamped {
    createdAt: string;
}
interface Child extends Base, Timestamped, External {
    name: string;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("heritage.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	base := findTSNodeForTest(result, basetypes.KindInterface, "Base")
	timestamped := findTSNodeForTest(result, basetypes.KindInterface, "Timestamped")
	child := findTSNodeForTest(result, basetypes.KindInterface, "Child")
	if base == nil || timestamped == nil || child == nil {
		t.Fatalf("expected Base, Timestamped, and Child interfaces, got %#v", result.Nodes)
	}
	requireTSEdgeForTest(t, result, child.ID, base.ID, basetypes.EdgeExtends)
	requireTSEdgeForTest(t, result, child.ID, timestamped.ID, basetypes.EdgeExtends)
	requireTSUnresolvedTargetForTest(t, result, child.ID, "External", basetypes.EdgeExtends)
}

func findTSNodeForTest(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

func requireTSEdgeForTest(t *testing.T, result *basetypes.ExtractionResult, from, to string, kind basetypes.EdgeKind) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge != nil && edge.From == from && edge.To == to && edge.Kind == kind {
			return
		}
	}
	t.Fatalf("expected edge %s --%s--> %s", from, kind, to)
}

func requireTSUnresolvedTargetForTest(t *testing.T, result *basetypes.ExtractionResult, from, targetName string, kind basetypes.EdgeKind) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || edge.From != from || edge.Kind != kind {
			continue
		}
		toNode := basetypes.ToNodeFromID(edge.To)
		if !toNode.IsResolved && toNode.Name == targetName {
			return
		}
	}
	t.Fatalf("expected unresolved edge %s --%s--> %s", from, kind, targetName)
}

func TestExtractEnum(t *testing.T) {
	src := []byte(`enum Color {
    Red, Green, Blue
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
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
	result, err := extractor.Extract("test.ts", src, nil)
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
