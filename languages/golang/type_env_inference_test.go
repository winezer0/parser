package golang

import (
	"context"
	"testing"

	"github.com/winezer0/parser/tsitter"
	goGrammar "github.com/winezer0/parser/tsitter/golang"
)

// TestGoCompositeLiteralType extracts stable type identities from supported Go composite forms.
func TestGoCompositeLiteralType(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"named", "package p\ntype Local struct{}\nvar _ = Local{}", "Local"},
		{"qualified", "package p\nvar _ = pkg.Remote{}", "pkg.Remote"},
		{"generic", "package p\nvar _ = Box[string]{}", "Box"},
		{"qualified_generic", "package p\nvar _ = pkg.Box[string]{}", "pkg.Box"},
		{"pointer", "package p\ntype Local struct{}\nvar _ = &Local{}", "Local"},
		{"slice_literal_has_no_receiver_type", "package p\nvar _ = []string{}", ""},
		{"map_literal_has_no_receiver_type", "package p\nvar _ = map[string]int{}", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(tc.source)
			if got := goCompositeLiteralForSource(t, src); got != tc.want {
				t.Fatalf("compositeLiteralType() = %q, want %q", got, tc.want)
			}
		})
	}
}

// goCompositeLiteralForSource parses source and returns its first composite literal type.
func goCompositeLiteralForSource(t *testing.T, src []byte) string {
	t.Helper()
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(goGrammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, src)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	var find func(*tsitter.Node) *tsitter.Node
	find = func(node *tsitter.Node) *tsitter.Node {
		if node == nil {
			return nil
		}
		if node.Type() == "composite_literal" {
			return node
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := find(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	node := find(tree.RootNode())
	if node == nil {
		t.Fatal("missing composite_literal node")
	}
	return compositeLiteralType(node, src)
}
