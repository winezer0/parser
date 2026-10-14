package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	tsitter "github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/golang"
)

// TestGoLocalGenericDeclarationKeepsTypedAs verifies explicit generic local types retain their named type edge.
func TestGoLocalGenericDeclarationKeepsTypedAs(t *testing.T) {
	const source = `package sample
type Box[T any] struct{ Value T }
func run() {
	var value Box[string]
	var pointer *Box[string]
	_ = value
	_ = pointer
}`
	bytes := []byte(source)
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(grammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(t.Context(), nil, bytes)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	var varSpec *tsitter.Node
	walkAST(tree.RootNode(), func(node *tsitter.Node) bool {
		if node != nil && node.Type() == "var_spec" {
			varSpec = node
			return false
		}
		return true
	})
	if varSpec == nil || varSpec.ChildByFieldName("type") == nil {
		t.Fatalf("generic local has no type field: %v", varSpec)
	}
	if !isGoDirectNamedType(varSpec.ChildByFieldName("type")) {
		t.Fatalf("generic local type %s is not a direct named type", varSpec.ChildByFieldName("type").Type())
	}
	result, err := NewGoExtractor().Extract("generic-local.go", bytes, nil)
	if err != nil {
		t.Fatal(err)
	}
	localIDs := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && (node.Name == "value" || node.Name == "pointer") {
			localIDs[node.Name] = node.ID
		}
	}
	if localIDs["value"] == "" || localIDs["pointer"] == "" {
		t.Fatalf("generic local IDs=%v", localIDs)
	}
	for name, localID := range localIDs {
		found := false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeTypedAs && edge.From == localID && basetypes.ToNodeFromID(edge.To).Name == "Box" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing typed_as from generic local %s; edges=%v", name, result.Edges)
		}
	}
}
