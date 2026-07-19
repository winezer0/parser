package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoNegative_StringLiteralNotExtracted 验证字符串中的代码不会被提取为符号节点
func TestGoNegative_StringLiteralNotExtracted(t *testing.T) {
	src := []byte(`package main

import "fmt"

func main() {
	s := "func fakeHandler(w http.ResponseWriter, r *http.Request) {}"
	fmt.Println(s)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// 验证字符串中的 function 签名不会被提取为 KindFunction 节点
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "fakeHandler" {
			t.Fatal("string literal 'fakeHandler' should NOT be extracted as a function node")
		}
	}

	// 验证字符串中的类型不会被提取
	for _, n := range result.Nodes {
		if n.Name == "ResponseWriter" || n.Name == "Request" {
			t.Fatalf("type %q from string literal should NOT be extracted", n.Name)
		}
	}

	// 正向验证：main 函数应该正常存在
	if n := findGoNodeResult(result, basetypes.KindFunction, "main"); n == nil {
		t.Fatal("expected function 'main' to be extracted")
	}
}

// TestGoNegative_CommentNotExtracted 验证注释中的代码不会被提取为符号节点
func TestGoNegative_CommentNotExtracted(t *testing.T) {
	src := []byte(`package main

// This is a helper function: func hello() string { return "world" }
// You can use type User struct { Name string }

func realFunc() string {
	/* func embeddedInBlock() int { return 42 } */
	return "ok"
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// 验证注释中的 function 不会被提取
	for _, n := range result.Nodes {
		if n.Name == "hello" || n.Name == "embeddedInBlock" {
			t.Fatalf("function %q from a comment should NOT be extracted", n.Name)
		}
	}

	// 验证注释中的 type 不会被提取
	for _, n := range result.Nodes {
		if n.Name == "User" && n.Kind == basetypes.KindType {
			t.Fatal("type 'User' from a comment should NOT be extracted")
		}
	}

	// 正向验证：realFunc 应该正常存在
	if n := findGoNodeResult(result, basetypes.KindFunction, "realFunc"); n == nil {
		t.Fatal("expected function 'realFunc' to be extracted")
	}
}

// TestGoNegative_PrivateVisibility 验证私有函数的 visibility 元数据正确
func TestGoNegative_PrivateVisibility(t *testing.T) {
	src := []byte(`package main

func privateHelper() string { return "secret" }
func PublicFunc() string { return privateHelper() }
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("test.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "privateHelper" {
			vis, _ := n.Meta[basetypes.MetaVisibility].(string)
			if vis != "private" {
				t.Errorf("privateHelper visibility should be 'private', got %q", vis)
			}
		}
		if n.Kind == basetypes.KindFunction && n.Name == "PublicFunc" {
			vis, _ := n.Meta[basetypes.MetaVisibility].(string)
			if vis != "public" {
				t.Errorf("PublicFunc visibility should be 'public', got %q", vis)
			}
		}
	}
}

// findGoNodeResult 在结果中查找指定类型和名称的节点
func findGoNodeResult(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, n := range result.Nodes {
		if n.Kind == kind && n.Name == name {
			return n
		}
	}
	return nil
}
