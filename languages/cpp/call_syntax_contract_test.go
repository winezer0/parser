package cpp

import (
	"testing"

	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
	cppgrammar "github.com/winezer0/parser/tsitter/cpp"
)

// cppContractSyntax finds one requested syntax node while keeping its tree alive for the test.
func cppContractSyntax(t *testing.T, source, kind string) (*sitter.Node, []byte) {
	t.Helper()
	src := []byte(source)
	tree, err := prequery.ParseFile(src, cppgrammar.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tree.Close)
	var found *sitter.Node
	walkCppNodes(tree.RootNode(), func(node *sitter.Node) bool {
		if found != nil {
			return false
		}
		if node.Type() == kind {
			found = node
			return false
		}
		return true
	})
	if found == nil {
		t.Fatalf("missing %s in %s", kind, source)
	}
	return found, src
}

// TestCppCallSyntaxPreservesQualifiedScope keeps nested namespace and class scopes separate from method names.
func TestCppCallSyntaxPreservesQualifiedScope(t *testing.T) {
	for _, tc := range []struct {
		expr, name, receiver string
		member               bool
		arity                int
	}{
		{"run(1)", "run", "", false, 1},
		{"box.run(1,2)", "run", "box", true, 2},
		{"box->run()", "run", "box", true, 0},
		{"Box::run()", "run", "Box", true, 0},
		{"space::Box::run()", "run", "space::Box", true, 0},
		{"::Box::run()", "run", "Box", true, 0},
		{"run(args...)", "run", "", false, -1},
		{"(*callback)(1)", "callback", "", false, 1},
		{"factory()(1)", "", "", false, 1},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			node, src := cppContractSyntax(t, "void use(){ "+tc.expr+"; }", "call_expression")
			if got := cppCallName(node, src); got != tc.name {
				t.Errorf("call name=%q want=%q", got, tc.name)
			}
			if got := cppCallReceiverText(node, src); got != tc.receiver {
				t.Errorf("receiver=%q want=%q", got, tc.receiver)
			}
			if got := cppIsMemberCallNode(node); got != tc.member {
				t.Errorf("member=%t", got)
			}
			if got := cppCallArity(node); got != tc.arity {
				t.Errorf("arity=%d want=%d", got, tc.arity)
			}
		})
	}
}

// TestCppNonCallSyntaxDoesNotInventCallees keeps incomplete or unrelated syntax out of call evidence.
func TestCppNonCallSyntaxDoesNotInventCallees(t *testing.T) {
	for _, tc := range []struct{ source, kind string }{
		{"int value;", "declaration"}, {"void run(){ value; }", "identifier"}, {"// pending declaration", "translation_unit"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			node, src := cppContractSyntax(t, tc.source, tc.kind)
			if cppCallName(node, src) != "" || cppCallReceiverText(node, src) != "" || cppIsMemberCallNode(node) || cppCallArity(node) != -1 {
				t.Fatal("unrelated syntax produced a call")
			}
			if cppMemberCallReceiverText(node, src) != "" || cppQualifiedCallReceiverText(node, src) != "" || cppFieldExpressionReceiverNode(node) != nil {
				t.Fatal("unrelated syntax produced a receiver")
			}
		})
	}
}
