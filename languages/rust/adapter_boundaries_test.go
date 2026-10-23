package rust

import (
	"context"
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/rust"
)

// TestRustSemanticTypePathBoundaries prevents short-name fallback across module boundaries.
func TestRustSemanticTypePathBoundaries(t *testing.T) {
	source := []byte(`struct Root {} mod model { trait Service {} struct Record {} }`)
	root := parseRustAdapterSyntax(t, string(source))
	for _, tc := range []struct {
		path, want string
		kind       basetypes.NodeKind
	}{
		{"Root", "struct_item", basetypes.KindType},
		{"crate::model::Service", "trait_item", basetypes.KindInterface},
		{"missing::Record", "", ""},
		{"Record", "", ""},
		{"model::Missing", "", ""},
		{"", "", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			node, _, _, kind := findTypeNodeInAST(root, tc.path, source)
			actual := ""
			if node != nil {
				actual = node.Type()
			}
			if actual != tc.want || kind != tc.kind {
				t.Fatalf("definition=%q kind=%q want=%q/%q", actual, kind, tc.want, tc.kind)
			}
		})
	}
	if node, _, _, _ := findTypeNodeInAST(nil, "Root", source); node != nil {
		t.Fatal("missing syntax selected a definition")
	}
}

// TestRustGroupedImportSyntaxBoundaries keeps nested paths and malformed fragments distinct.
func TestRustGroupedImportSyntaxBoundaries(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want []string
	}{
		{"{one, two,}", []string{"one", "two"}},
		{"crate::{,one,}", []string{"crate::one"}},
		{"crate::{one}::{two}", []string{"crate::{one}::{two}"}},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			if got := expandRustUsePath(tc.raw); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("paths=%v want=%v", got, tc.want)
			}
		})
	}
	if got := matchingRustBrace("{unfinished", 0); got != -1 {
		t.Fatalf("unclosed brace=%d", got)
	}
	if got := normalizeRustTypeName("Item = Other"); got != "Item" {
		t.Fatalf("type boundary=%q", got)
	}
	if got := stripRustGenericArgs(""); got != "" {
		t.Fatalf("empty type=%q", got)
	}
	if got := rustDeclaredTypeRef(""); got.Annotation != basetypes.TypeAnnotationAbsent || got.EmitEdge {
		t.Fatalf("absent annotation=%+v", got)
	}
}

// parseRustAdapterSyntax preserves real grammar ownership for adapter boundary assertions.
func parseRustAdapterSyntax(t *testing.T, source string) *tsitter.Node {
	t.Helper()
	p := tsitter.NewParser()
	t.Cleanup(p.Close)
	if err := p.SetLanguage(grammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := p.ParseCtx(context.Background(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tree.Close)
	return tree.RootNode()
}

// TestRustCaptureReferenceCategories rejects syntax labels and declarations independently of names.
func TestRustCaptureReferenceCategories(t *testing.T) {
	for _, tc := range []struct {
		source, parent string
		want           bool
	}{
		{`fn run(){ let marker=1; }`, "let_declaration", false},
		{`fn run(){ let x=marker; }`, "let_declaration", true},
		{`fn run(){ S { marker: 1 }; }`, "field_initializer", false},
		{`fn run(){ S { field: marker }; }`, "field_initializer", true},
		{`fn run(){ other::marker; }`, "scoped_identifier", false},
		{`fn run(marker:i32){}`, "parameter", false},
		{`fn run(){ sink(marker); }`, "arguments", true},
	} {
		t.Run(tc.source, func(t *testing.T) {
			source := []byte(tc.source)
			root := parseRustAdapterSyntax(t, tc.source)
			var token *tsitter.Node
			walkRustNodes(root, func(node *tsitter.Node) bool {
				if node.Content(source) == "marker" && node.Parent() != nil && node.Parent().Type() == tc.parent {
					token = node
				}
				return true
			})
			if token == nil {
				t.Fatal("expected marker token missing")
			}
			if got := rustValueReference(token); got != tc.want {
				t.Fatalf("value reference=%t want=%t", got, tc.want)
			}
		})
	}
}

// TestRustMethodDispatchCollision rejects two distinct methods in either insertion order.
func TestRustMethodDispatchCollision(t *testing.T) {
	first := &basetypes.Node{ID: "first", Kind: basetypes.KindMethod, Name: "hit", TypeName: "A", Meta: map[string]any{basetypes.MetaReceiver: "A"}}
	second := &basetypes.Node{ID: "second", Kind: basetypes.KindMethod, Name: "hit", TypeName: "A", Meta: map[string]any{basetypes.MetaReceiver: "A"}}
	for _, nodes := range [][]*basetypes.Node{{nil, first, second}, {second, first}, {first, first}} {
		result := &basetypes.ExtractionResult{Nodes: nodes}
		index := (&RustHandler{}).buildRustMethodIndex(result)
		want := ""
		if len(nodes) == 2 && nodes[0] == nodes[1] {
			want = "first"
		}
		if got := findRustMethodNodeID(index, "A", "hit"); got != want {
			t.Fatalf("method=%q want=%q", got, want)
		}
	}
	if rustMethodArgCount(nil, "missing") != nil || rustMethodArgCount(&basetypes.ExtractionResult{}, "missing") != nil {
		t.Fatal("missing method gained arity")
	}
}

// TestRustClosureProjectionRejectsCorruptEvidence never selects a closure from a mismatched fact.
func TestRustClosureProjectionRejectsCorruptEvidence(t *testing.T) {
	source := []byte(`fn run(){ let c=||1; c(); }`)
	root := parseRustAdapterSyntax(t, string(source))
	result, err := NewRustExtractor().Extract("projection.rs", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	projection := newRustExpressionContext(source, result, root)
	var fact basetypes.LexicalBindingFact
	for _, binding := range result.LexicalSnapshot.Bindings {
		if binding.Name == "c" {
			fact = binding
		}
	}
	if projection.closureDeclaration(fact) == "" {
		t.Fatal("valid exact initializer not selected")
	}
	wrong := *fact.CallableDeclaration
	wrong.Column++
	corrupt := fact
	corrupt.CallableDeclaration = &wrong
	if projection.closureDeclaration(corrupt) != "" {
		t.Fatal("mismatched initializer selected")
	}
	missing := fact
	missing.Declaration = basetypes.LexicalPosition{Line: 100, Column: 1}
	if projection.closureDeclaration(missing) != "" {
		t.Fatal("missing declaration selected")
	}
	projection.result = &basetypes.ExtractionResult{}
	if projection.closureDeclaration(fact) != "" {
		t.Fatal("missing closure graph node selected")
	}
}

// TestRustLiteralAndParenthesizedFlow preserves scalar source identity across expression wrappers.
func TestRustLiteralAndParenthesizedFlow(t *testing.T) {
	for _, tc := range []struct{ expression, want string }{
		{"true", "true"}, {"'x'", "'x'"}, {"(true)", "true"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("literal.rs", []byte(`fn run(){ let selected=`+tc.expression+`; }`), nil)
			if err != nil {
				t.Fatal(err)
			}
			var local string
			for _, node := range result.Nodes {
				if node.Name == "selected" {
					local = node.ID
				}
			}
			var actual []string
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.To == local {
					actual = append(actual, basetypes.ToNodeFromID(edge.From).Name)
				}
			}
			if len(actual) != 1 || actual[0] != tc.want {
				t.Fatalf("sources=%v want=%q", actual, tc.want)
			}
		})
	}
}
