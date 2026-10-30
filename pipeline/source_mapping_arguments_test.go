package pipeline

import (
	"testing"

	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/python"
)

// TestMappingExpansionRejectsIncompleteDescriptors prevents partial facts from malformed grammar configuration.
func TestMappingExpansionRejectsIncompleteDescriptors(t *testing.T) {
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(python.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	source := []byte(`target(**{"second": value})`)
	tree, err := parser.ParseCtx(t.Context(), nil, source)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	err = tree.WithRootNode(func(root *tsitter.Node) error {
		argument := firstBindingGrammarNode(root, "dictionary_splat")
		if argument == nil {
			t.Fatal("mapping expansion missing")
		}
		base := SourceMappingExpansionSyntax{Expansion: "dictionary_splat", Mapping: "dictionary", Entry: "pair", KeyField: "key", ValueField: "value", KeyName: func(*tsitter.Node, []byte) (string, bool) { return "second", true }}
		for _, field := range []string{"descriptor", "decoder", "expansion", "mapping", "entry", "key", "value", "unknown", "empty"} {
			t.Run(field, func(t *testing.T) {
				descriptor := base
				syntax := SourceBindingSyntax{MappingExpansion: &descriptor}
				switch field {
				case "descriptor":
					syntax.MappingExpansion = nil
				case "decoder":
					descriptor.KeyName = nil
				case "expansion":
					descriptor.Expansion = "missing"
				case "mapping":
					descriptor.Mapping = "missing"
				case "entry":
					descriptor.Entry = "missing"
				case "key":
					descriptor.KeyField = "missing"
				case "value":
					descriptor.ValueField = "missing"
				case "unknown":
					descriptor.KeyName = func(*tsitter.Node, []byte) (string, bool) { return "", false }
				case "empty":
					descriptor.KeyName = func(*tsitter.Node, []byte) (string, bool) { return "", true }
				}
				if values, ok := expandedMappingArguments(argument, source, syntax, nil); ok || len(values) != 0 {
					t.Fatal("incomplete mapping produced arguments")
				}
			})
		}
		if _, ok := expandedMappingArguments(nil, source, SourceBindingSyntax{MappingExpansion: &base}, nil); ok {
			t.Fatal("nil expansion produced arguments")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
