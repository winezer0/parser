package basetypes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCanonicalEndpointRequiresExplicitContext prevents same-name cross-language/package promotion.
func TestCanonicalEndpointRequiresExplicitContext(t *testing.T) {
	for _, test := range []struct {
		name, language, pkg string
		matches             bool
	}{
		{"same context", LanguageGo, "local", true},
		{"different language", LanguagePython, "local", false},
		{"different package", LanguageGo, "other", false},
		{"unspecified context", "", "", true},
	} {
		for _, column := range []int{0, 1, 9} {
			t.Run(test.name+LexicalPosition{Line: 2, Column: column}.Identity(), func(t *testing.T) {
				node := &Node{Kind: KindFunction, Name: "run", Language: LanguageGo, PkgName: "local", FilePath: "main.go", StartLine: 2, StartCol: 1}
				node.InitNodeID()
				target := ToNode{NodeKind: KindFunction, Name: "run", Language: test.language, PkgName: test.pkg, FilePath: "main.go", StartLine: 2, StartCol: column}
				edge := &Edge{Kind: EdgeReferences, From: node.ID}
				edge.SetTarget(target)
				result := &ExtractionResult{Nodes: []*Node{node}, Edges: []*Edge{edge}}
				CanonicalizeKnownNodeEndpoints(result)
				if test.matches {
					require.Equal(t, node.ID, result.Edges[0].To)
				} else {
					require.Equal(t, target.NativeNodeID(), result.Edges[0].To)
				}
			})
		}
	}
}
