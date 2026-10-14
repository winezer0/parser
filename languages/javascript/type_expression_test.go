package javascript

import (
	"context"
	"testing"

	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/javascript"
)

// TestJSTypeExpressionEvidenceFollowsParenthesizedFields checks explicit constructor chains.
func TestJSTypeExpressionEvidenceFollowsParenthesizedFields(t *testing.T) {
	source := []byte("class A { child = new B(); value() { return this; } }\nclass B {}\nconst p = new A();\n(p).child;\n")
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(javascript.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, source)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	index := jsBuildTypeEnv(tree.RootNode(), source)
	fields := jsFieldInfoIndex{"A::child": {fieldType: "B"}}
	want := map[string]string{"identifier:p": "A", "parenthesized_expression:(p)": "A",
		"member_expression:(p).child": "B", "new_expression:new B()": "B", "this:this": "A"}
	seen := map[string]bool{}
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		key := node.Type() + ":" + node.Content(source)
		if key == "identifier:p" && node.StartPoint().Row == 2 {
			return
		}
		if expected, ok := want[key]; ok {
			if actual := index.exprType(node, "A", fields); actual != expected {
				t.Errorf("%s type = %q, want %q", key, actual, expected)
			}
			seen[key] = true
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(tree.RootNode())
	for key := range want {
		if !seen[key] {
			t.Errorf("missing syntax node %s", key)
		}
	}
}
