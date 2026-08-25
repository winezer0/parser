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
	if len(facts.Declarations) != 1 || facts.Declarations[0].Text != "run" {
		t.Fatalf("declarations = %#v", facts.Declarations)
	}
	if len(facts.Imports) != 1 || len(facts.Aliases["alias"]) != 1 {
		t.Fatalf("imports/aliases = %#v / %#v", facts.Imports, facts.Aliases)
	}
	if len(facts.Identifiers) == 0 || len(facts.Literals) == 0 || len(facts.Comments) == 0 {
		t.Fatalf("syntax categories incomplete: identifiers=%d literals=%d comments=%d", len(facts.Identifiers), len(facts.Literals), len(facts.Comments))
	}
	if len(facts.Scopes) == 0 {
		t.Fatal("scope facts are empty")
	}
}
