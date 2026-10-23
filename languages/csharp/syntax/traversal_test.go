package syntax

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/csharp"
)

// TestWalkPruning preserves siblings while excluding a rejected subtree.
func TestWalkPruning(t *testing.T) {
	tree, err := prequery.ParseFile([]byte("class A {} class B {}"), grammar.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	var got []string
	Walk(tree.RootNode(), func(node *sitter.Node) bool {
		got = append(got, node.Type())
		return node.Type() != "class_declaration"
	})
	want := []string{"compilation_unit", "class_declaration", "class_declaration"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("visited=%v want=%v", got, want)
	}
}

// TestWalkNil does not invoke the visitor for a missing syntax tree.
func TestWalkNil(t *testing.T) {
	Walk(nil, func(*sitter.Node) bool {
		t.Fatal("nil tree invoked visitor")
		return true
	})
}
