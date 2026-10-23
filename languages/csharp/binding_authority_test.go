package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpMissingLexicalAuthorityDoesNotSelectGraphSpelling checks missing-fact safety.
func TestCSharpMissingLexicalAuthorityDoesNotSelectGraphSpelling(t *testing.T) {
	root, src := csharpContractSyntax(t, "class Known { void Run() { Known.Execute(); } }", "compilation_unit")
	result, err := NewCSharpExtractor().Extract("missing.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	context := newCSharpExpressionContext(src, result, root)
	var identifier = root
	for _, site := range context.sites {
		if site.Content(src) == "Known" {
			identifier = site
		}
	}
	for _, extraction := range []*basetypes.ExtractionResult{nil, {Nodes: result.Nodes}} {
		context.result = extraction
		if lookup := context.lookup(identifier, "Known", ""); lookup.State != basetypes.LexicalUnknown {
			t.Fatalf("missing facts selected a binding: %+v", lookup)
		}
		if got := context.receiverType("Known", identifier); got != "" {
			t.Fatalf("missing facts selected a receiver type: %q", got)
		}
	}
	if context.valueType(nil) != "" || context.lookup(nil, "Known", "").State != basetypes.LexicalUnknown {
		t.Fatal("missing source coordinates selected a target")
	}
}

// TestCSharpGlobalUsingPersistsScopeBoundary records cross-file uncertainty explicitly.
func TestCSharpGlobalUsingPersistsScopeBoundary(t *testing.T) {
	result, err := NewCSharpExtractor().Extract("global.cs", []byte("global using Alias = Remote.Service; class User {}"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFile {
			if node.Meta[basetypes.MetaGlobalLexicalBoundary] != true {
				t.Fatalf("global using lost its cross-file boundary: %+v", node.Meta)
			}
			return
		}
	}
	t.Fatal("missing file node")
}
