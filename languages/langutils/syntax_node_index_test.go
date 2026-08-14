package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

// TestBuildSyntaxNodeIndexGroupsNodes verifies source-order type grouping.
func TestBuildSyntaxNodeIndexGroupsNodes(t *testing.T) {
	tree, err := prequery.ParseFile([]byte("package main\nfunc a() {}\nfunc b() {}\n"), golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	index := BuildSyntaxNodeIndex(tree.RootNode())
	functions := index.Nodes("function_declaration")
	if len(functions) != 2 {
		t.Fatalf("function count = %d, want 2", len(functions))
	}
	if functions[0].StartPoint().Row >= functions[1].StartPoint().Row {
		t.Fatal("function nodes are not in source order")
	}
}

// TestGetSyntaxNodeIndexCachesInHandlerCtx verifies lazy context reuse.
func TestGetSyntaxNodeIndexCachesInHandlerCtx(t *testing.T) {
	tree, err := prequery.ParseFile([]byte("package main\nfunc a() {}\n"), golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	ctx := basetypes.NewHandlerCtx()
	first := GetSyntaxNodeIndex(ctx, tree.RootNode())
	second := GetSyntaxNodeIndex(ctx, tree.RootNode())
	if first == nil || first != second {
		t.Fatal("expected cached syntax-node index")
	}
	if got := len(first.Nodes("function_declaration")); got != 1 {
		t.Fatalf("function count = %d, want 1", got)
	}
}
