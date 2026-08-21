package basetypes

import "testing"

func TestBuildImportBindingFactsAssignsStableOrdinals(t *testing.T) {
	edges := []*Edge{
		MakeEdge("file", ToNode{NodeKind: KindImport, PkgName: "pkg", Name: "b", Alias: "b"}, EdgeImports, "main.ts", 1),
		MakeEdge("file", ToNode{NodeKind: KindImport, PkgName: "pkg", Name: "a", Alias: "a"}, EdgeImports, "main.ts", 1),
	}
	facts, err := BuildImportBindingFacts(edges, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 2 || facts[0].LocalName != "a" || facts[0].BindingOrdinal != 0 || facts[1].LocalName != "b" || facts[1].BindingOrdinal != 1 {
		t.Fatalf("facts=%+v", facts)
	}
}

func TestBuildImportBindingFactsRejectsLocalConflict(t *testing.T) {
	_, err := BuildImportBindingFacts(nil, []ImportBindingFact{
		{ImportPath: "one", LocalName: "alias", ImportedName: "a"},
		{ImportPath: "two", LocalName: "alias", ImportedName: "b"},
	})
	if err == nil {
		t.Fatal("expected local binding conflict")
	}
}
