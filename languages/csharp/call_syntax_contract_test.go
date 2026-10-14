package csharp

import (
	"testing"

	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/csharp"
)

// csharpContractSyntax selects real syntax while retaining the source tree for each assertion.
func csharpContractSyntax(t *testing.T, source, kind string) (*sitter.Node, []byte) {
	t.Helper()
	src := []byte(source)
	tree, err := prequery.ParseFile(src, grammar.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tree.Close)
	var found *sitter.Node
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil || found != nil {
			return
		}
		if node.Type() == kind {
			found = node
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(tree.RootNode())
	if found == nil {
		t.Fatalf("missing %s in %s", kind, source)
	}
	return found, src
}

// TestCSharpCallSyntaxKeepsGenericNames separates generic arguments and receiver syntax from callable identity.
func TestCSharpCallSyntaxKeepsGenericNames(t *testing.T) {
	for _, tc := range []struct{ expr, name, receiver string }{
		{"Run(input)", "Run", ""}, {"Run<Item>(input)", "Run", ""},
		{"box.Run<Item>(input)", "Run", "box"}, {"box?.Run(input)", "Run", "box"},
		{"(Run)(input)", "Run", ""},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			node, src := csharpContractSyntax(t, "class Test { void Use(){"+tc.expr+";} }", "invocation_expression")
			call := buildCSharpDeferredCall(node, src)
			if call.name != tc.name || call.receiver != tc.receiver {
				t.Errorf("structural call=%+v", call)
			}
			if target := csCallTarget(node, src); target.Name != tc.name {
				t.Errorf("flow target=%+v want=%s", target, tc.name)
			}
		})
	}
}
