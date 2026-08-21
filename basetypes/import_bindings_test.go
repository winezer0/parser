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

func TestBuildImportBindingFactsSkipsNonBindingImports(t *testing.T) {
	edges := []*Edge{
		{Kind: EdgeImports, Line: 1, To: ToNode{NodeKind: KindImport, PkgName: "./polyfill", Name: "./polyfill"}.ToNodeID(), Meta: map[string]any{MetaBindingKind: ImportBindingKindSideEffect}},
		{Kind: EdgeImports, Line: 2, To: ToNode{NodeKind: KindImport, PkgName: "./lazy", Name: "./lazy"}.ToNodeID(), Meta: map[string]any{MetaBindingKind: ImportBindingKindDynamic}},
		{Kind: EdgeImports, Line: 3, To: ToNode{NodeKind: KindImport, PkgName: "pkg", Name: "pkg"}.ToNodeID(), Meta: map[string]any{MetaBindingKind: ImportBindingKindWildcard}},
	}
	facts, err := BuildImportBindingFacts(edges, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 0 {
		t.Fatalf("facts=%+v, want no local bindings", facts)
	}
}

func TestBuildImportBindingFactsMergesExplicitAndEdgeFacts(t *testing.T) {
	edges := []*Edge{
		{Kind: EdgeImports, Line: 4, To: ToNode{NodeKind: KindImport, PkgName: "sdk", Name: "sdk"}.ToNodeID()},
		{Kind: EdgeImports, Line: 4, Alias: "run", To: ToNode{NodeKind: KindImport, PkgName: "sdk", Name: "execute"}.ToNodeID()},
	}
	facts, err := BuildImportBindingFacts(edges, []ImportBindingFact{{ImportPath: "sdk", LocalName: "client", ImportedName: "default", StartLine: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 2 || facts[0].LocalName != "client" || facts[1].LocalName != "run" {
		t.Fatalf("facts=%+v", facts)
	}
}
