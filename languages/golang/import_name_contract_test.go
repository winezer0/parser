package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoConfiguredImportNamesRetainEvidence uses dependency-declared names instead of path basenames.
func TestGoConfiguredImportNamesRetainEvidence(t *testing.T) {
	src := []byte("package demo\nimport \"example.com/vendor/v2\"\nfunc use(){actual.Run()}")
	pc := &basetypes.ParserContext{Module: &basetypes.ModuleContext{ImportNames: basetypes.ImportNames{ByPath: map[string]string{"example.com/vendor/v2": "actual"}}}}
	result, err := NewGoExtractor().Run("imports.go", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 {
		t.Fatalf("bindings=%#v", result.ImportBindingFacts)
	}
	fact := result.ImportBindingFacts[0]
	if fact.LocalName != "actual" || fact.DeclaredPackageName != "actual" || fact.ResolutionSource != basetypes.ImportBindingSourceUserConfig || fact.Origin != basetypes.OriginASTResolved {
		t.Fatalf("binding=%#v", fact)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			target := basetypes.ToNodeFromID(edge.To)
			if target.PkgName != "example.com/vendor/v2" || target.Name != "Run" {
				t.Fatalf("call target=%#v", target)
			}
			return
		}
	}
	t.Fatal("missing imported call")
}
