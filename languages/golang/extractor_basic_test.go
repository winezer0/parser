package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestExtractFunction 测试函数提取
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

// TestExtractMethod 测试方法提取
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
	if methodNode.ArgCount == nil || *methodNode.ArgCount != 0 {
		t.Fatalf("expected method arg count 0, got %#v", methodNode.ArgCount)
	}
}

// TestExtractType 测试类型提取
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

// TestExtractInterface 测试接口提取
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

// TestExtractImport 测试导入提取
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

	var importNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport && n.Name == "fmt" {
			importNode = n
			break
		}
	}
	if importNode == nil {
		t.Fatal("expected import node 'fmt' not found")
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
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports {
			if e.Alias != "w" {
				t.Fatalf("expected import edge alias w, got %q", e.Alias)
			}
			return
		}
	}
	t.Fatal("expected import edge not found")
}

// TestExtractVariable 测试变量提取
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

// TestExtractConst 测试常量提取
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

// TestExtractEnum 测试枚举提取（iota）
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

// TestLanguage 测试语言名称
func TestLanguage(t *testing.T) {
	extractor := NewGoExtractor()
	if extractor.Language() != "go" {
		t.Errorf("expected language 'go', got %s", extractor.Language())
	}
}

// TestExtensions 测试文件扩展名
func TestExtensions(t *testing.T) {
	extractor := NewGoExtractor()
	exts := extractor.Extensions()
	if len(exts) != 1 || exts[0] != ".go" {
		t.Errorf("expected extensions ['.go'], got %v", exts)
	}
}

// TestMultipleFunctions 测试多个函数提取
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

// TestVisibilityPublic 测试公开函数可见性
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

	// 验证两个函数都被提取
	funcCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction {
			funcCount++
		}
	}
	if funcCount < 2 {
		t.Errorf("expected at least 2 functions, got %d", funcCount)
	}

	// 验证公开函数可见性
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "PublicFunc" {
			if vis, ok := n.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
				t.Errorf("expected PublicFunc visibility 'public', got %v", n.Meta[basetypes.MetaVisibility])
			}
		}
	}
}

// TestDocComment 提取文档注释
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
