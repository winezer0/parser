package basetypes

import (
	"testing"

	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestBuildSyntaxNodeIndexGroupsNodes(t *testing.T) {
	tree, err := prequery.ParseFile([]byte("package main\nfunc a() {}\nfunc b() {}\n"), golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	index := buildSyntaxNodeIndex(tree.RootNode())
	functions := index.Nodes("function_declaration")
	if len(functions) != 2 {
		t.Fatalf("function count = %d, want 2", len(functions))
	}
	if functions[0].StartPoint().Row >= functions[1].StartPoint().Row {
		t.Fatal("syntax nodes are not in source order")
	}
}

func TestHandlerCtxOwnsSyntaxNodeIndex(t *testing.T) {
	tree, err := prequery.ParseFile([]byte("package main\nfunc a() {}\n"), golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	ctx := NewHandlerCtx()
	first := ctx.GetSyntaxFacts(tree.RootNode())
	second := ctx.GetSyntaxFacts(tree.RootNode())
	if first == nil || first != second {
		t.Fatal("expected FileFactIndex to cache the syntax index")
	}
	if ctx.GetFileFactIndex() == nil || ctx.GetFileFactIndex().SyntaxFacts() != first || len(first.All()) == 0 {
		t.Fatal("syntax index was not stored in FileFactIndex")
	}
}
