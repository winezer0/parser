package basetypes

import (
	"testing"

	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

func TestBuildSyntaxFactsIndexesSharedLightweightFacts(t *testing.T) {
	source := []byte("package sample\n// comment\nimport alias \"net/http\"\nfunc run() { value := \"literal\"; _ = value }\n")
	tree, err := prequery.ParseFile(source, golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	facts := BuildSyntaxFacts(&ExtractionResult{
		Nodes:              []*Node{{Kind: KindFunction, Name: "run", StartLine: 4, EndLine: 4}},
		ImportBindingFacts: []ImportBindingFact{{ImportPath: "net/http", LocalName: "alias", ImportedName: "default"}},
	}, source, tree.RootNode())
	if facts == nil || len(facts.All()) == 0 {
		t.Fatal("syntax facts did not retain the shared node index")
	}
	if declarations := facts.Declarations(); len(declarations) != 1 || declarations[0].Text != "run" {
		t.Fatalf("declarations = %#v", declarations)
	}
	if len(facts.Imports()) != 1 || len(facts.Aliases()["alias"]) != 1 {
		t.Fatalf("imports/aliases = %#v / %#v", facts.Imports(), facts.Aliases())
	}
	if len(facts.Identifiers()) == 0 || len(facts.Literals()) == 0 || len(facts.Comments()) == 0 {
		t.Fatalf("syntax categories incomplete: identifiers=%d literals=%d comments=%d", len(facts.Identifiers()), len(facts.Literals()), len(facts.Comments()))
	}
	if len(facts.Scopes()) == 0 {
		t.Fatal("scope facts are empty")
	}
}

func TestSyntaxFactColumnsRemainUTF8BytesAfterUnicodePrefix(t *testing.T) {
	source := []byte("package sample\nfunc run() { _ = 你好; _ = target }\n")
	tree, err := prequery.ParseFile(source, golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()

	facts := BuildSyntaxFacts(nil, source, tree.RootNode())
	lineStart := 0
	for offset, value := range source {
		if value == '\n' {
			lineStart = offset + 1
			break
		}
	}
	wantColumn := 1
	for _, value := range source[lineStart:] {
		if value == 't' {
			break
		}
		wantColumn++
	}
	for _, identifier := range facts.Identifiers() {
		if identifier.Text == "target" {
			if identifier.StartLine != 2 || identifier.StartCol != wantColumn {
				t.Fatalf("target position = %d:%d, want 2:%d UTF-8 byte column", identifier.StartLine, identifier.StartCol, wantColumn)
			}
			return
		}
	}
	t.Fatal("target identifier was not indexed")
}

func TestSyntaxFactsQueriesReturnCopies(t *testing.T) {
	facts := &SyntaxFacts{
		declarations: []SyntaxFact{{Text: "original"}},
		imports:      []ImportBindingFact{{LocalName: "alias"}},
		aliases:      map[string][]ImportBindingFact{"alias": {{LocalName: "alias"}}},
	}

	declarations := facts.Declarations()
	declarations[0].Text = "mutated"
	imports := facts.Imports()
	imports[0].LocalName = "mutated"
	aliases := facts.Aliases()
	aliases["alias"][0].LocalName = "mutated"
	delete(aliases, "alias")

	if facts.Declarations()[0].Text != "original" {
		t.Fatal("declaration query exposed mutable storage")
	}
	if facts.Imports()[0].LocalName != "alias" {
		t.Fatal("import query exposed mutable storage")
	}
	if facts.Aliases()["alias"][0].LocalName != "alias" {
		t.Fatal("alias query exposed mutable storage")
	}
}
