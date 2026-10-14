package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractFunction test function extraction
func TestExtractFunction(t *testing.T) {
	src := []byte(`package main

func GetUser(id int) (string, error) {
	return "user", nil
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "GetUser" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'GetUser' not found")
	}
	if funcNode.StartLine != 3 {
		t.Errorf("expected start line 3, got %d", funcNode.StartLine)
	}
	if funcNode.Meta[basetypes.MetaVisibility] != "public" {
		t.Errorf("expected visibility 'public'")
	}
}

// TestExtractGroupedPackageVariables verifies each var specification becomes a precise declaration.
func TestExtractGroupedPackageVariables(t *testing.T) {
	src := []byte(`package main

var (
	ServerHost = "0.0.0.0"
	ServerPort = 8089
	DataSourceName string
)

func configure() {
	var LocalOnly = 1
}
`)
	result, err := NewGoExtractor().Extract("config.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"ServerHost": 4, "ServerPort": 5, "DataSourceName": 6}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindVariable && node.Name == "LocalOnly" {
			t.Fatal("function-local var must not become a package variable")
		}
		if node.Kind != basetypes.KindVariable {
			continue
		}
		line, ok := want[node.Name]
		if !ok {
			continue
		}
		if node.StartLine != line {
			t.Fatalf("variable %s line = %d, want %d", node.Name, node.StartLine, line)
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing grouped variable declarations: %v", want)
	}
}

// TestExtractMethod test method extraction
func TestExtractMethod(t *testing.T) {
	src := []byte(`package main

type Server struct{}

func (s *Server) Start() error { return nil }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "Start" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'Start' not found")
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "Server" {
		t.Errorf("expected receiver 'Server', got %v", methodNode.Meta[basetypes.MetaReceiver])
	}
	if methodNode.ArgCount == nil || !methodNode.ArgCount.Contains(0) {
		t.Fatalf("expected method arg count 0, got %#v", methodNode.ArgCount)
	}
}

// TestExtractType test type extraction
func TestExtractType(t *testing.T) {
	src := []byte(`package main

type Config struct {
	Host string
	Port int
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var typeNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "Config" {
			typeNode = n
			break
		}
	}
	if typeNode == nil {
		t.Fatal("expected type node 'Config' not found")
	}
}

// TestExtractInterface test interface extraction
func TestExtractInterface(t *testing.T) {
	src := []byte(`package main

type Reader interface {
	Read(p []byte) (int, error)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "Reader" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'Reader' not found")
	}
}

// TestExtractImport test import extraction
func TestExtractImport(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "fmt" || result.ImportBindingFacts[0].LocalName != "fmt" {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}

func TestExtractImportAlias(t *testing.T) {
	src := []byte(`package main

import w "example.com/wechat"

func main() { _ = w.Client{} }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].LocalName != "w" || result.ImportBindingFacts[0].ImportPath != "example.com/wechat" {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}

// TestExtractSpecialImports verifies side-effect, wildcard, and CGO import facts.
func TestExtractSpecialImports(t *testing.T) {
	src := []byte(`package main

import (
	_ "example.com/side-effect"
	. "example.com/wildcard"
	"C"
)
`)
	result, err := NewGoExtractor().Extract("imports.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	bindings := map[string]*basetypes.ImportBindingFact{}
	for index := range result.ImportBindingFacts {
		binding := &result.ImportBindingFacts[index]
		bindings[binding.ImportPath] = binding
	}
	for path, kind := range map[string]string{
		"example.com/side-effect": basetypes.ImportBindingKindSideEffect,
		"example.com/wildcard":    basetypes.ImportBindingKindWildcard,
		"C":                       basetypes.ImportBindingKindPackage,
	} {
		binding := bindings[path]
		if binding == nil || binding.BindingKind != kind {
			t.Fatalf("binding %q = %#v, want kind %q", path, binding, kind)
		}
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFile && node.Meta[basetypes.MetaUsesCGO] == true {
			return
		}
	}
	t.Fatal("file metadata does not mark CGO use")
}

// TestExtractVariable test variable extraction
func TestExtractVariable(t *testing.T) {
	src := []byte(`package main

var GlobalVar = "test"
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var varNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "GlobalVar" {
			varNode = n
			break
		}
	}
	if varNode == nil {
		t.Fatal("expected variable node 'GlobalVar' not found")
	}
}

// TestExtractConst test constant extraction
func TestExtractConst(t *testing.T) {
	src := []byte(`package main

const MaxRetries = 3
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var constNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindConstant && n.Name == "MaxRetries" {
			constNode = n
			break
		}
	}
	if constNode == nil {
		t.Fatal("expected constant node 'MaxRetries' not found")
	}
}

// TestExtractEnum test enumeration extraction (iota)
func TestExtractEnum(t *testing.T) {
	src := []byte(`package main

type Color int
const (
	Red Color = iota
	Green
	Blue
)
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	enumCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEnumMember {
			enumCount++
		}
	}
	if enumCount < 3 {
		t.Errorf("expected at least 3 enum members, got %d", enumCount)
	}
}

// TestLanguage test language name
func TestLanguage(t *testing.T) {
	extractor := NewGoExtractor()
	if extractor.Language() != "go" {
		t.Errorf("expected language 'go', got %s", extractor.Language())
	}
}

// TestExtensions test file extensions
func TestExtensions(t *testing.T) {
	extractor := NewGoExtractor()
	exts := extractor.Extensions()
	if len(exts) != 1 || exts[0] != ".go" {
		t.Errorf("expected extensions ['.go'], got %v", exts)
	}
}

// TestMultipleFunctions tests multiple function extractions
func TestMultipleFunctions(t *testing.T) {
	src := []byte(`package main

func A() {}
func B() {}
func C() {}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	funcCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction {
			funcCount++
		}
	}
	if funcCount < 3 {
		t.Errorf("expected at least 3 function nodes, got %d", funcCount)
	}
}

// TestVisibilityPublic tests public function visibility
func TestVisibilityPublic(t *testing.T) {
	src := []byte(`package main

func PublicFunc() {}
func privateFunc() {}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Verify that both functions are extracted
	funcCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction {
			funcCount++
		}
	}
	if funcCount < 2 {
		t.Errorf("expected at least 2 functions, got %d", funcCount)
	}

	// Verify public function visibility
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "PublicFunc" {
			if vis, ok := n.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
				t.Errorf("expected PublicFunc visibility 'public', got %v", n.Meta[basetypes.MetaVisibility])
			}
		}
	}
}

// TestDocComment extracts documentation comments
func TestDocComment(t *testing.T) {
	src := []byte(`package main

// GetUser retrieves a user by ID
func GetUser(id int) string { return "" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "GetUser" {
			doc, _ := n.Meta[basetypes.MetaDoc].(string)
			if doc == "" {
				t.Error("expected doc comment for GetUser")
			}
			break
		}
	}
}
