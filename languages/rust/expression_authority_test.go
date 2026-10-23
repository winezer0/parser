package rust

import (
	"context"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/rust"
)

// TestRustExpressionAuthority checks syntax inference only after canonical name selection.
func TestRustExpressionAuthority(t *testing.T) {
	for _, tc := range []struct{ expression, want string }{
		{"x", "A"}, {"inferred", "A"}, {"&x", "A"}, {"(x)", "A"}, {"x as A", "A"}, {"A{}", "A"}, {"make()", "A"}, {"missing", ""}, {"42", ""}, {"x.missing", ""},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			source := []byte(`struct A {} fn make()->A { A{} } fn run(x:A){ let inferred=A{}; let value=` + tc.expression + `; }`)
			p := tsitter.NewParser()
			defer p.Close()
			if err := p.SetLanguage(grammar.GetLanguage()); err != nil {
				t.Fatal(err)
			}
			tree, err := p.ParseCtx(context.Background(), nil, source)
			if err != nil {
				t.Fatal(err)
			}
			defer tree.Close()
			result, err := NewRustExtractor().Extract("expression.rs", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			projection := newRustExpressionContext(source, result, tree.RootNode())
			var value *tsitter.Node
			walkRustNodes(tree.RootNode(), func(node *tsitter.Node) bool {
				if node.Type() == "let_declaration" && node.ChildByFieldName("pattern").Content(source) == "value" {
					value = node.ChildByFieldName("value")
				}
				return true
			})
			if got := projection.valueType(value); got != tc.want {
				t.Fatalf("type=%q want=%q", got, tc.want)
			}
		})
	}
}

// TestRustMissingAuthorityCannotSelectByName rejects incomplete projection contexts.
func TestRustMissingAuthorityCannotSelectByName(t *testing.T) {
	projection := newRustExpressionContext(nil, &basetypes.ExtractionResult{}, nil)
	if projection.lookup("x", "", nil).State != basetypes.LexicalUnknown || projection.valueType(nil) != "" || projection.typeReference("", nil) != "" || projection.typeReference("fn()", nil) != "" {
		t.Fatal("missing source authority produced evidence")
	}
	if projection.bindingType(basetypes.LexicalBindingFact{}) != "" || projection.closureDeclaration(basetypes.LexicalBindingFact{}) != "" {
		t.Fatal("missing declaration produced evidence")
	}
	if rustBaseReference(nil) != nil || rustParameterToken(nil) != nil {
		t.Fatal("missing syntax produced a token")
	}
	_, meta := projection.callTarget(rustDeferredCall{name: "missing"})
	if meta[basetypes.MetaLexicalState] != basetypes.LexicalUnknown {
		t.Fatal(meta)
	}
	if (&RustHandler{}).findRustFieldNodeID(nil, "T", "x") != "" || (&RustHandler{}).findRustFieldNodeID(projection.result, "", "x") != "" {
		t.Fatal("missing receiver selected a field")
	}
}

// TestRustFieldCollisionStaysUnknown checks both graph-index construction paths.
func TestRustFieldCollisionStaysUnknown(t *testing.T) {
	for _, indexed := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			first := &basetypes.Node{ID: "first", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaReceiver: "T"}}
			second := &basetypes.Node{ID: "second", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaReceiver: "T"}}
			nodes := []*basetypes.Node{first, first, second}
			if reverse {
				nodes = []*basetypes.Node{second, first, second}
			}
			result := &basetypes.ExtractionResult{Nodes: nodes}
			if indexed {
				result.FileFactIndex = basetypes.BuildFileFactIndex(result)
			}
			if id := (&RustHandler{}).findRustFieldNodeID(result, "T", "value"); id != "" {
				t.Fatalf("indexed=%v reverse=%v selected=%s", indexed, reverse, id)
			}
		}
	}
}
