package csharp

import (
	"github.com/winezer0/parser/languages/csharp/framework"
	"testing"
)

// TestCSharpRoutePathRequiresLiteral rejects dynamic expressions and preserves punctuation inside literals.
func TestCSharpRoutePathRequiresLiteral(t *testing.T) {
	for _, tc := range []struct{ args, want string }{
		{`("/a,b", Name="route")`, "/a,b"}, {`(Paths.Users)`, ""}, {`("/" + suffix)`, ""},
		{`($"/{name}")`, ""}, {`(Name="route")`, ""}, {`(template: "/users")`, "/users"},
		{`(@"/verbatim")`, "/verbatim"}, {`()`, ""}, {``, ""},
	} {
		t.Run(tc.args, func(t *testing.T) {
			node, src := csharpContractSyntax(t, "class Test { [HttpGet"+tc.args+"] void Run(){} }", "attribute")
			if got := framework.AttributeRoutePath(node, src); got != tc.want {
				t.Errorf("path=%q want=%q", got, tc.want)
			}
		})
	}
}
