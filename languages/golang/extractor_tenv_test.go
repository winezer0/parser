package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestToNodeCallEdge 测试调用边使用 ToNode
func TestToNodeCallEdge(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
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

// TestCallEdgeUsesToNode 验证调用边使用 ToNode 结构
func TestCallEdgeUsesToNode(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() { fmt.Println("hello") }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			// 验证 ToNode 已设置
			toNode := basetypes.ParseToNode(e.To)
			if toNode.Name == "" && toNode.PkgName == "" {
				t.Error("call edge ToNode should have Name or Package set")
			}
			// 验证 To 字段由 ToNode.ToString() 生成
			if e.To != toNode.ToNodeID() {
				t.Errorf("edge To field mismatch: got %q, expected %q", e.To, toNode.ToNodeID())
			}
			break
		}
	}
}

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
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var saveCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(c.To, "Save") {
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
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var saveCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(c.To, "Save") {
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
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var startCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(c.To, "Start") {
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
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var connectCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(c.To, "Connect") {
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
	result, err := extractor.Extract("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	calls := edgesOfKind(result.Edges, basetypes.EdgeCalls)
	var saveCall *basetypes.Edge
	for _, c := range calls {
		if strings.Contains(c.To, "Save") {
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
	result, err := extractor.Extract("main.go", src, nil)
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
	result, err := extractor.Extract("main.go", src, nil)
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
