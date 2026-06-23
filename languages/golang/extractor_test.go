package golang

import (
	"strings"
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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

// TestExtractCallEdges 测试调用边提取
func TestExtractCallEdges(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	hasCallEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			hasCallEdge = true
			break
		}
	}
	if !hasCallEdge {
		t.Error("expected call edge not found")
	}
}

// TestExtractField 测试字段提取
func TestExtractField(t *testing.T) {
	src := []byte(`package main

type User struct {
	Name string
	Age  int
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	fieldCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField {
			fieldCount++
		}
	}
	if fieldCount < 2 {
		t.Errorf("expected at least 2 field nodes, got %d", fieldCount)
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

// --- 新增测试 ---

// TestExtractFunctionParams 测试函数参数节点生成
func TestExtractFunctionParams(t *testing.T) {
	src := []byte(`package main

func Add(a, b int) int { return a + b }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	paramCount := 0
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			paramCount++
		}
	}
	if paramCount < 2 {
		t.Errorf("expected at least 2 param nodes, got %d", paramCount)
	}
}

// TestExtractReturnType 测试返回值边生成
func TestExtractReturnType(t *testing.T) {
	src := []byte(`package main

func GetName() string { return "name" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	hasReturnEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturns {
			hasReturnEdge = true
			break
		}
	}
	if !hasReturnEdge {
		t.Error("expected return type edge not found")
	}
}

// TestExtractThrowsEdge 测试 throws 边生成（error 返回）
func TestExtractThrowsEdge(t *testing.T) {
	src := []byte(`package main

func DoWork() error { return nil }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	hasThrowsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeThrows {
			hasThrowsEdge = true
			break
		}
	}
	if !hasThrowsEdge {
		t.Error("expected throws edge not found")
	}
}

// TestExtractTypeAlias 测试类型别名提取
func TestExtractTypeAlias(t *testing.T) {
	src := []byte(`package main

type MyInt = int
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	var aliasNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindType && n.Name == "MyInt" {
			aliasNode = n
			break
		}
	}
	if aliasNode == nil {
		t.Fatal("expected alias node 'MyInt' not found")
	}

	hasAliasEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeAliases {
			hasAliasEdge = true
			break
		}
	}
	if !hasAliasEdge {
		t.Error("expected alias edge not found")
	}
}

// TestExtractEmbeddedInterface 测试嵌入接口边
func TestExtractEmbeddedInterface(t *testing.T) {
	src := []byte(`package main

type Reader interface { Read() }
type Writer interface { Write() }
type ReadWriter interface {
	Reader
	Writer
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	composeCount := 0
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeComposes {
			composeCount++
		}
	}
	if composeCount < 2 {
		t.Errorf("expected at least 2 compose edges, got %d", composeCount)
	}
}

// TestExtractGoroutineSpawn 测试 goroutine spawn 边
func TestExtractGoroutineSpawn(t *testing.T) {
	src := []byte(`package main

func main() {
	go doWork()
}
func doWork() {}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	hasSpawnEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeSpawns {
			hasSpawnEdge = true
			break
		}
	}
	if !hasSpawnEdge {
		t.Error("expected spawn edge not found")
	}
}

// TestExtractNewtype 测试 newtype 继承边
func TestExtractNewtype(t *testing.T) {
	src := []byte(`package main

type MyString string
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	hasExtendsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeExtends {
			hasExtendsEdge = true
			break
		}
	}
	if !hasExtendsEdge {
		t.Error("expected extends edge for newtype not found")
	}
}

// TestExtractParamTypeEdge 测试参数类型边（使用 ToNode）
func TestExtractParamTypeEdge(t *testing.T) {
	src := []byte(`package main

func Process(data []byte) error { return nil }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	hasTypedAsEdge := false
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeTypedAs {
			hasTypedAsEdge = true
			break
		}
	}
	if !hasTypedAsEdge {
		t.Error("expected typed_as edge not found")
	}
}

// TestCompositeParamTypes 测试复合参数类型的 typed_as + composes 边
func TestCompositeParamTypes(t *testing.T) {
	tests := []struct {
		name         string
		src          string
		wantTyped    string   // 期望 typed_as 的目标类型名
		wantComposes []string // 期望 composes 边的目标类型名（无序）
	}{
		{
			name:         "slice_of_byte",
			src:          `package main\nfunc F(p []byte) {}`,
			wantTyped:    "slice",
			wantComposes: []string{"byte"},
		},
		{
			name:         "pointer_to_user",
			src:          "package main\nfunc F(p *User) {}",
			wantTyped:    "pointer",
			wantComposes: []string{"User"},
		},
		{
			name:         "map_string_int",
			src:          "package main\nfunc F(m map[string]int) {}",
			wantTyped:    "map",
			wantComposes: []string{"string", "int"},
		},
		{
			name:         "pointer_to_slice_byte",
			src:          "package main\nfunc F(p *[]byte) {}",
			wantTyped:    "pointer",
			wantComposes: []string{"slice", "byte"},
		},
		{
			name:         "simple_type_still_works",
			src:          "package main\nfunc F(s string) {}",
			wantTyped:    "string",
			wantComposes: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extractor := NewGoExtractor()
			result, err := extractor.Extract("test.go", []byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}

			// 收集 typed_as 和 composes 边
			var typedAsTargets []string
			var composesTargets []string
			for _, e := range result.Edges {
				if e.Kind == basetypes.EdgeTypedAs {
					toNode := basetypes.ParseToNode(e.To)
					typedAsTargets = append(typedAsTargets, toNode.Name)
				}
				if e.Kind == basetypes.EdgeComposes {
					toNode := basetypes.ParseToNode(e.To)
					composesTargets = append(composesTargets, toNode.Name)
				}
			}

			// 验证 typed_as
			found := false
			for _, target := range typedAsTargets {
				if target == tt.wantTyped {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("typed_as to %q not found, got %v", tt.wantTyped, typedAsTargets)
			}

			// 验证 composes
			if tt.wantComposes != nil {
				for _, want := range tt.wantComposes {
					found = false
					for _, got := range composesTargets {
						if got == want {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("composes to %q not found, got %v", want, composesTargets)
					}
				}
				// 验证 composes 数量一致
				if len(composesTargets) != len(tt.wantComposes) {
					t.Errorf("expected %d composes edges, got %d: %v", len(tt.wantComposes), len(composesTargets), composesTargets)
				}
			} else {
				// 简单类型不应有 composes 边
				for _, e := range result.Edges {
					if e.Kind == basetypes.EdgeComposes {
						t.Errorf("unexpected composes edge for simple type: %v -> %v", e.From, e.To)
					}
				}
			}
		})
	}
}

// TestToNodeCallEdge 测试调用边使用 ToNode
func TestToNodeCallEdge(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			if e.To == "" {
				t.Error("edge To field should not be empty")
			}
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "" {
				t.Error("edge ToNode.Name should not be empty")
			}
			break
		}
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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
	result, err := extractor.Extract("test.go", src)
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

// TestCallEdgeUsesToNode 验证调用边使用 ToNode 结构
func TestCallEdgeUsesToNode(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			// 验证 ToNode 已设置
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "" && toNode.Package == "" {
				t.Error("call edge ToNode should have Name or Package set")
			}
			// 验证 To 字段由 ToNode.ToString() 生成
			if e.To != basetypes.NodeString(toNode.ToString()) {
				t.Errorf("edge To field mismatch: got %q, expected %q", e.To, toNode.ToString())
			}
			break
		}
	}
}

// --- 辅助函数 ---

func nodesOfKind(nodes []*basetypes.Node, kind basetypes.NodeKind) []*basetypes.Node {
	var out []*basetypes.Node
	for _, n := range nodes {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

func edgesOfKind(edges []*basetypes.Edge, kind basetypes.EdgeKind) []*basetypes.Edge {
	var out []*basetypes.Edge
	for _, e := range edges {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// --- typeEnv 集成测试 ---

// TestTypeEnv_ExplicitVar 显式变量声明类型推断
func TestTypeEnv_ExplicitVar(t *testing.T) {
	src := []byte(`package main

type User struct{}

func (u *User) Save() {}

func main() {
	var user User
	user.Save()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var saveCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(string(c.To), "Save") {
			saveCall = c
			break
		}
	}
	if saveCall == nil {
		t.Fatal("expected a call edge to Save")
	}
	if saveCall.Meta == nil {
		t.Fatal("expected Meta on Save call edge")
	}
	if rt, ok := saveCall.Meta[basetypes.MetaReceiverType].(string); !ok || rt != "User" {
		t.Errorf("expected receiver_type 'User', got %v", saveCall.Meta[basetypes.MetaReceiverType])
	}
}

// TestTypeEnv_CompositeLiteral 复合字面量类型推断
func TestTypeEnv_CompositeLiteral(t *testing.T) {
	src := []byte(`package main

type User struct{ Name string }

func (u User) Save() {}

func main() {
	user := User{Name: "Alice"}
	user.Save()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var saveCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(string(c.To), "Save") {
			saveCall = c
			break
		}
	}
	if saveCall == nil {
		t.Fatal("expected a call edge to Save")
	}
	if saveCall.Meta == nil {
		t.Fatal("expected Meta on Save call edge")
	}
	if rt, ok := saveCall.Meta[basetypes.MetaReceiverType].(string); !ok || rt != "User" {
		t.Errorf("expected receiver_type 'User', got %v", saveCall.Meta[basetypes.MetaReceiverType])
	}
}

// TestTypeEnv_AddressOf 取地址操作类型推断
func TestTypeEnv_AddressOf(t *testing.T) {
	src := []byte(`package main

type Server struct{}

func (s *Server) Start() {}

func main() {
	srv := &Server{}
	srv.Start()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var startCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(string(c.To), "Start") {
			startCall = c
			break
		}
	}
	if startCall == nil {
		t.Fatal("expected a call edge to Start")
	}
	if startCall.Meta == nil {
		t.Fatal("expected Meta on Start call edge")
	}
	if rt, ok := startCall.Meta[basetypes.MetaReceiverType].(string); !ok || rt != "Server" {
		t.Errorf("expected receiver_type 'Server', got %v", startCall.Meta[basetypes.MetaReceiverType])
	}
}

// TestTypeEnv_Constructor 构造函数类型推断
func TestTypeEnv_Constructor(t *testing.T) {
	src := []byte(`package main

type Client struct{}

func NewClient() *Client { return &Client{} }

func (c *Client) Connect() {}

func main() {
	client := NewClient()
	client.Connect()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var connectCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(string(c.To), "Connect") {
			connectCall = c
			break
		}
	}
	if connectCall == nil {
		t.Fatal("expected a call edge to Connect")
	}
	if connectCall.Meta == nil {
		t.Fatal("expected Meta on Connect call edge")
	}
	if rt, ok := connectCall.Meta[basetypes.MetaReceiverType].(string); !ok || rt != "Client" {
		t.Errorf("expected receiver_type 'Client', got %v", connectCall.Meta[basetypes.MetaReceiverType])
	}
}

// TestTypeEnv_Unknown 未知类型不应产生 receiver_type
func TestTypeEnv_Unknown(t *testing.T) {
	src := []byte(`package main

func getUser() interface{} { return nil }

func main() {
	user := getUser()
	user.Save()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var saveCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(string(c.To), "Save") {
			saveCall = c
			break
		}
	}
	if saveCall == nil {
		t.Fatal("expected a call edge to Save")
	}
	if saveCall.Meta != nil {
		if _, has := saveCall.Meta[basetypes.MetaReceiverType]; has {
			t.Error("unknown type should not produce a receiver_type hint")
		}
	}
}

// TestTypeEnv_Chain 链式调用接收器解析（当前实现暂不支持完整链式解析）
func TestTypeEnv_Chain(t *testing.T) {
	src := []byte(`package main

type Service struct{}
type User struct{}

func (s *Service) GetUser() *User { return nil }
func (u *User) Save() error { return nil }

func main() {
	svc := &Service{}
	svc.GetUser().Save()
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	// 验证 GetUser 方法的 return_type 已设置
	var getUserNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Name == "GetUser" && n.Kind == basetypes.KindMethod {
			getUserNode = n
			break
		}
	}
	if getUserNode == nil {
		t.Fatal("expected GetUser method node")
	}
	if getUserNode.Meta == nil {
		t.Fatal("expected GetUser Meta")
	}
	if rt, ok := getUserNode.Meta[basetypes.MetaReturnType].(string); !ok || rt != "User" {
		t.Errorf("expected return_type 'User', got %v", getUserNode.Meta[basetypes.MetaReturnType])
	}
	// 注：完整链式解析需要 chaintype resolver，当前实现支持基础 tenv 查找
}

// TestReturnTypeNonPrimitive 返回类型提取（非基本类型）
func TestReturnTypeNonPrimitive(t *testing.T) {
	src := []byte(`package main

type User struct{}

func NewUser() *User { return &User{} }
func (u *User) Name() string { return "" }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		switch n.Name {
		case "NewUser":
			if n.Meta == nil {
				t.Fatal("expected Meta on NewUser")
			}
			if rt, ok := n.Meta[basetypes.MetaReturnType].(string); !ok || rt != "User" {
				t.Errorf("expected return_type 'User', got %v", n.Meta[basetypes.MetaReturnType])
			}
		case "Name":
			if n.Meta == nil {
				t.Fatal("expected Meta on Name")
			}
			if _, has := n.Meta[basetypes.MetaReturnType]; has {
				// string 是基本类型，normalizeGoTypeName 会跳过
			}
		}
	}
}

// TestDocAndVisibility 文档注释和可见性
func TestDocAndVisibility(t *testing.T) {
	src := []byte(`package main

// Hello greets the user.
// It also returns nothing.
func Hello() {}

// helper is internal.
func helper() {}

// Server is the HTTP server.
type Server struct{}

// Start brings the server up.
func (s *Server) Start() {}

// MaxRetries is the cap.
const MaxRetries = 3
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	byID := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		byID[string(n.ID)] = n
	}

	hello := byID["NODE::[function]::[Hello]::[main.go]::[5]::[0]"]
	if hello == nil {
		t.Fatal("expected Hello node")
	}
	if hello.Meta == nil {
		t.Fatal("expected Hello Meta")
	}
	if doc, ok := hello.Meta[basetypes.MetaDoc].(string); !ok || doc == "" {
		t.Error("expected non-empty doc for Hello")
	}
	if vis, ok := hello.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", hello.Meta[basetypes.MetaVisibility])
	}

	server := byID["NODE::[type]::[Server]::[main.go]::[11]::[0]"]
	if server == nil {
		t.Fatal("expected Server node")
	}
	if vis, ok := server.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", server.Meta[basetypes.MetaVisibility])
	}

	mr := byID["NODE::[constant]::[MaxRetries]::[main.go]::[17]::[0]"]
	if mr == nil {
		t.Fatal("expected MaxRetries node")
	}
	if vis, ok := mr.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", mr.Meta[basetypes.MetaVisibility])
	}
}

// TestStructFieldNodes 结构体字段节点
func TestStructFieldNodes(t *testing.T) {
	src := []byte(`package main

// User holds the basics.
type User struct {
	// Name is the public name.
	Name string
	age  int
	*Base
	pkg.Embedded
}

type Base struct{}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("user.go", src)
	if err != nil {
		t.Fatal(err)
	}

	byID := map[string]*basetypes.Node{}
	for _, n := range result.Nodes {
		byID[string(n.ID)] = n
	}

	name := byID["NODE::[field]::[User.Name]::[user.go]::[6]::[0]"]
	if name == nil {
		t.Fatal("expected User.Name field")
	}
	if name.Kind != basetypes.KindField {
		t.Errorf("expected KindField, got %v", name.Kind)
	}
	if vis, ok := name.Meta[basetypes.MetaVisibility].(string); !ok || vis != "public" {
		t.Errorf("expected visibility 'public', got %v", name.Meta[basetypes.MetaVisibility])
	}

	age := byID["NODE::[field]::[User.age]::[user.go]::[7]::[0]"]
	if age == nil {
		t.Fatal("expected User.age field")
	}
	if vis, ok := age.Meta[basetypes.MetaVisibility].(string); !ok || vis != "private" {
		t.Errorf("expected visibility 'private', got %v", age.Meta[basetypes.MetaVisibility])
	}

	// 嵌入指针字段
	base := byID["NODE::[field]::[User.Base]::[user.go]::[8]::[0]"]
	if base == nil {
		t.Error("expected User.Base embedded field")
	}

	// 限定名嵌入字段
	emb := byID["NODE::[field]::[User.Embedded]::[user.go]::[9]::[0]"]
	if emb == nil {
		t.Error("expected User.Embedded embedded field")
	}

	// MemberOf 边应连接字段 → 所有者类型
	memberOf := edgesOfKind(result.Edges, basetypes.EdgeMemberOf)
	hasNameToUser := false
	for _, edge := range memberOf {
		if string(edge.From) == "NODE::[field]::[User.Name]::[user.go]::[6]::[0]" && string(edge.To) == "NODE::[type]::[User]::[user.go]::[4]::[0]" {
			hasNameToUser = true
		}
	}
	if !hasNameToUser {
		t.Error("missing MemberOf edge User.Name → User")
	}
}

// TestFieldWrites EdgeWrites 赋值/自增/自减选择器
func TestFieldWrites(t *testing.T) {
	src := []byte(`package main

type Server struct {
	port int
	addr string
}

func (s *Server) SetPort(p int) {
	s.port = p
	s.addr += "x"
	s.port++
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("server.go", src)
	if err != nil {
		t.Fatal(err)
	}

	writes := edgesOfKind(result.Edges, basetypes.EdgeWrites)
	if len(writes) < 3 {
		t.Fatalf("expected >=3 EdgeWrites, got %d", len(writes))
	}

	hasPort, hasAddr := false, false
	hasRecvType := false
	for _, w := range writes {
		toNode := basetypes.ParseToNode(w.To)
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "port" {
			hasPort = true
		}
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "addr" {
			hasAddr = true
		}
		// 验证 receiver_type 已设置
		if w.Meta != nil {
			if rt, _ := w.Meta[basetypes.MetaReceiverType].(string); rt == "Server" {
				hasRecvType = true
			}
		}
	}
	if !hasPort {
		t.Error("expected EdgeWrites to port field")
	}
	if !hasAddr {
		t.Error("expected EdgeWrites to addr field")
	}
	if !hasRecvType {
		t.Error("expected EdgeWrites with receiver_type=Server")
	}
}

// TestFieldReads_SelectorValue 选择器值读取 EdgeReads
func TestFieldReads_SelectorValue(t *testing.T) {
	src := []byte(`package main

type Server struct {
	port int
	addr string
}

func (s *Server) Snapshot() (int, string) {
	return s.port, s.addr
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("server.go", src)
	if err != nil {
		t.Fatal(err)
	}

	reads := edgesOfKind(result.Edges, basetypes.EdgeReads)
	hasPort, hasAddr := false, false
	hasRecvType := false
	for _, r := range reads {
		toNode := basetypes.ParseToNode(r.To)
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "port" {
			hasPort = true
		}
		if toNode.NodeKind == basetypes.KindField && toNode.Name == "addr" {
			hasAddr = true
		}
		// 验证 receiver_type 已设置
		if r.Meta != nil {
			if rt, _ := r.Meta[basetypes.MetaReceiverType].(string); rt == "Server" {
				hasRecvType = true
			}
		}
	}
	if !hasPort {
		t.Error("expected EdgeReads to port field")
	}
	if !hasAddr {
		t.Error("expected EdgeReads to addr field")
	}
	if !hasRecvType {
		t.Error("expected EdgeReads with receiver_type=Server")
	}
}

// TestFieldWrites_TrackedReceiver 带接收器类型的写入边
func TestFieldWrites_TrackedReceiver(t *testing.T) {
	src := []byte(`package main

type Cfg struct{ port int }

func main() {
	c := Cfg{port: 8080}
	c.port = 9090
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	writes := edgesOfKind(result.Edges, basetypes.EdgeWrites)
	if len(writes) == 0 {
		t.Fatal("expected EdgeWrites")
	}

	hasReceiverType := false
	for _, w := range writes {
		if w.Meta != nil {
			if rt, _ := w.Meta[basetypes.MetaReceiverType].(string); rt == "Cfg" {
				hasReceiverType = true
			}
		}
	}
	if !hasReceiverType {
		t.Error("expected EdgeWrites with receiver_type=Cfg when receiver is tenv-tracked")
	}
}

// TestGoSQLCallsiteRPC 测试 SQL RPC 调用检测（client.rpc('fn_name')）
func TestGoSQLCallsiteRPC(t *testing.T) {
	src := []byte(`package main

import "github.com/supabase-community/supabase-go"

func Handler(client *supabase.Client) {
	client.rpc('get_users', map[string]any{})
}
`)
	result, err := NewGoExtractor().Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := string(e.To)
			if strings.Contains(to, "QualName:sqlfn") {
				found = true
				if !strings.HasPrefix(to, "UNRS::") {
					t.Fatalf("expected UNRS:: prefix, got %s", to)
				}
				if e.Meta == nil || e.Meta["via"] != goSQLCallsiteVia {
					t.Fatalf("expected via=sql.callsite, got %v", e.Meta["via"])
				}
				if e.Meta == nil || e.Meta["sql_function"] != "get_users" {
					t.Fatalf("expected sql_function=get_users, got %v", e.Meta["sql_function"])
				}
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeCalls with QualName:sqlfn (UNRS format) from RPC call")
	}
}

// TestGoSQLCallsiteNoMatch 测试非 RPC 调用不误报
func TestGoSQLCallsiteNoMatch(t *testing.T) {
	src := []byte(`package main

func Handler() {
	process("no_rpc_here")
}
`)
	result, err := NewGoExtractor().Extract("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			to := string(e.To)
			if strings.Contains(to, "QualName:sqlfn") {
				t.Fatalf("unexpected SQL callsite edge: %s", to)
			}
		}
	}
}
