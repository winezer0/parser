package golang

import (
	"reflect"
	"testing"

	sitter "github.com/winezer0/parser/tsitter"
)

// TestGoInterfaceEmbeddingSyntax keeps qualified and instantiated interface identities.
func TestGoInterfaceEmbeddingSyntax(t *testing.T) {
	for _, tc := range []struct {
		body string
		want []string
	}{
		{"Base", []string{"Base"}},
		{"pkg.Reader", []string{"pkg.Reader"}},
		{"pkg.Reader[int]", []string{"pkg.Reader"}},
		{"Reader[int]", []string{"Reader"}},
		{"~int | ~string", []string{"int", "string"}},
		{"Read(value pkg.Input) pkg.Output", nil},
		{"", nil},
	} {
		t.Run(tc.body, func(t *testing.T) {
			src := []byte("package demo\ntype Contract interface { " + tc.body + " }")
			root := parseGo(t, string(src))
			var iface *sitter.Node
			walkAST(root, func(node *sitter.Node) bool {
				if node.Type() == "interface_type" {
					iface = node
					return false
				}
				return true
			})
			if iface == nil {
				t.Fatal("missing interface")
			}
			if got := extractEmbeddedInterfaceTypes(iface, src); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("embedded=%v, want %v", got, tc.want)
			}
		})
	}
}
