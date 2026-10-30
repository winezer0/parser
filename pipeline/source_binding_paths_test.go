package pipeline

import (
	"testing"

	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/kotlin"
)

// TestSyntaxNodePathRejectsCompetingChildren prevents grammar paths from selecting an arbitrary repeated slot.
func TestSyntaxNodePathRejectsCompetingChildren(t *testing.T) {
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(kotlin.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("fun run() { target(first, second) }"))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	err = tree.WithRootNode(func(root *tsitter.Node) error {
		call := firstBindingGrammarNode(root, "call_expression")
		if call == nil {
			t.Fatal("call syntax missing")
		}
		for _, test := range []struct {
			name string
			path []string
			want string
		}{
			{"unique", []string{"call_suffix", "value_arguments"}, "value_arguments"},
			{"duplicate", []string{"call_suffix", "value_arguments", "value_argument"}, ""},
			{"missing", []string{"call_suffix", "missing", "value_argument"}, ""},
			{"identity", nil, "call_expression"},
		} {
			t.Run(test.name, func(t *testing.T) {
				node := syntaxNodePath(call, test.path)
				if node == nil && test.want != "" || node != nil && node.Type() != test.want {
					t.Fatalf("unexpected path selection: %v want=%s", node, test.want)
				}
			})
		}
		if syntaxNodePath(nil, []string{"call_suffix"}) != nil {
			t.Fatal("nil root produced syntax")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestSyntaxTransparentValueRejectsInvalidWrappers requires exactly one executable child.
func TestSyntaxTransparentValueRejectsInvalidWrappers(t *testing.T) {
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(kotlin.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("fun run() { target((value)) }"))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	err = tree.WithRootNode(func(root *tsitter.Node) error {
		for _, kind := range []string{"simple_identifier", "call_expression"} {
			node := firstBindingGrammarNode(root, kind)
			if node == nil {
				t.Fatalf("missing grammar subject %s", kind)
			}
			if syntaxTransparentValue(node, SourceBindingSyntax{TransparentValues: []string{kind}}, nil) != nil {
				t.Fatalf("ambiguous or empty wrapper admitted: %s", kind)
			}
			if kind == "simple_identifier" {
				outer, inner := syntaxReturnValues(node.Parent(), []byte("fun run() { target((value)) }"), SourceBindingSyntax{TransparentValues: []string{kind}}, nil)
				if outer != nil || inner != nil {
					t.Fatal("invalid wrapper produced a shifted return slot")
				}
			}
		}
		if syntaxTransparentValue(nil, SourceBindingSyntax{}, nil) != nil {
			t.Fatal("nil expression produced syntax")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// firstBindingGrammarNode locates a test subject in a native grammar tree without retaining it after release.
func firstBindingGrammarNode(node *tsitter.Node, kind string) *tsitter.Node {
	if node.Type() == kind {
		return node
	}
	for index := uint32(0); index < node.NamedChildCount(); index++ {
		if found := firstBindingGrammarNode(node.NamedChild(int(index)), kind); found != nil {
			return found
		}
	}
	return nil
}
