package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoNegative_StringLiteralNotExtracted Verifies that the code in the string is not extracted as symbol nodes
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

	// Verify that function signatures in strings are not extracted as KindFunction nodes
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "fakeHandler" {
			t.Fatal("string literal 'fakeHandler' should NOT be extracted as a function node")
		}
	}

	// Verify that the types in the string are not extracted
	for _, n := range result.Nodes {
		if n.Name == "ResponseWriter" || n.Name == "Request" {
			t.Fatalf("type %q from string literal should NOT be extracted", n.Name)
		}
	}

	// Forward verification: main function should exist normally
	if n := findGoNodeResult(result, basetypes.KindFunction, "main"); n == nil {
		t.Fatal("expected function 'main' to be extracted")
	}
}

// TestGoNegative_CommentNotExtracted Verifies that code in comments is not extracted as symbol nodes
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

	// Verify that functions in comments are not extracted
	for _, n := range result.Nodes {
		if n.Name == "hello" || n.Name == "embeddedInBlock" {
			t.Fatalf("function %q from a comment should NOT be extracted", n.Name)
		}
	}

	// Verify that type in comments will not be extracted
	for _, n := range result.Nodes {
		if n.Name == "User" && n.Kind == basetypes.KindType {
			t.Fatal("type 'User' from a comment should NOT be extracted")
		}
	}

	// Forward verification: realFunc should exist normally
	if n := findGoNodeResult(result, basetypes.KindFunction, "realFunc"); n == nil {
		t.Fatal("expected function 'realFunc' to be extracted")
	}
}

// TestGoNegative_PrivateVisibility verifies that the visibility metadata of private functions is correct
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

// findGoNodeResult finds a node of the specified type and name in the results
func findGoNodeResult(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, n := range result.Nodes {
		if n.Kind == kind && n.Name == name {
			return n
		}
	}
	return nil
}
