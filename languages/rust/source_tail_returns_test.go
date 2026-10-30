package rust

import (
	"testing"

	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
	rustgrammar "github.com/winezer0/parser/tsitter/rust"
)

// TestTailValueOwnership distinguishes returned branch values from conditions and evaluated statements.
func TestTailValueOwnership(t *testing.T) {
	for _, test := range []struct {
		name, body string
		want       bool
	}{
		{"nested comment", "{ { selected /* tail */ } // end\n }", true},
		{"consequence", "if ready { selected } else { other }", true},
		{"alternative", "if ready { other } else { selected }", true},
		{"condition", "if selected { other } else { other }", false},
		{"no alternative", "if ready { selected }", false},
		{"semicolon", "selected;", false},
		{"later value", "{ selected }; other", false},
		{"initializer", "let item = selected; item", false},
		{"closure", "let f = || { selected }; other", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := []byte("fn f() -> i32 { " + test.body + " }")
			tree, err := prequery.ParseFile(source, rustgrammar.GetLanguage())
			if err != nil {
				t.Fatal(err)
			}
			defer tree.Close()
			found := false
			visitRustSyntaxNodes(tree.RootNode(), func(node *tsitter.Node) bool {
				if node.Type() == "identifier" && node.Content(source) == "selected" {
					found = true
					if got := rustTailReturnValue(node); got != test.want {
						t.Errorf("tail ownership=%t, want %t", got, test.want)
					}
				}
				return true
			})
			if !found || rustTailReturnValue(tree.RootNode()) {
				t.Fatal("missing selected value or root incorrectly treated as return")
			}
		})
	}
}
