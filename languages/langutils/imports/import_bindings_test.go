package imports

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestUniqueImportBindingForLocalName(t *testing.T) {
	facts := []basetypes.ImportBindingFact{{ImportPath: "./a", LocalName: "api", ImportedName: "*"}}
	if got, ok := UniqueImportBindingForLocalName(facts, "api"); !ok || got.ImportPath != "./a" {
		t.Fatalf("binding = %#v, found = %v", got, ok)
	}
	if _, ok := UniqueImportBindingForLocalName([]basetypes.ImportBindingFact{
		{ImportPath: "./a", LocalName: "api", ImportedName: "*"},
		{ImportPath: "./b", LocalName: "api", ImportedName: "*"},
	}, "api"); ok {
		t.Fatal("conflicting bindings must remain unresolved")
	}
}

func TestNormalizeImportBindingFacts(t *testing.T) {
	facts, err := NormalizeImportBindingFacts("main.go", []basetypes.ImportBindingFact{
		{RawImportPath: "pkg", ImportPath: "pkg", LocalName: "b", ImportedName: "b", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, StartLine: 1, BindingKind: basetypes.ImportBindingKindNamed},
		{RawImportPath: "pkg", ImportPath: "pkg", LocalName: "a", ImportedName: "a", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, StartLine: 1, BindingKind: basetypes.ImportBindingKindNamed},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 2 || facts[0].LocalName != "a" || facts[0].BindingOrdinal != 0 || facts[1].LocalName != "b" || facts[1].BindingOrdinal != 1 {
		t.Fatalf("facts=%+v", facts)
	}
	wantSiteID := basetypes.BuildImportSiteID(basetypes.ImportBindingSourceParserHeuristic, "main.go", 1, 0)
	if facts[0].ImportSiteID != wantSiteID || facts[1].ImportSiteID != wantSiteID {
		t.Fatalf("site identities=%q,%q want=%q", facts[0].ImportSiteID, facts[1].ImportSiteID, wantSiteID)
	}
}

func TestNormalizeImportBindingFactsPreservesExplicitSiteIdentity(t *testing.T) {
	facts, err := NormalizeImportBindingFacts("main.go", []basetypes.ImportBindingFact{{
		ImportSiteID: "parser-site", RawImportPath: "pkg", ImportPath: "pkg", LocalName: "pkg",
		UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, BindingKind: basetypes.ImportBindingKindPackage,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 1 || facts[0].ImportSiteID != "parser-site" {
		t.Fatalf("facts=%+v", facts)
	}
}

func TestNormalizeImportBindingFactsGroupsAndSeparatesSites(t *testing.T) {
	facts, err := NormalizeImportBindingFacts("src/main.ts", []basetypes.ImportBindingFact{
		{RawImportPath: "pkg", ImportPath: "pkg", LocalName: "a", ImportedName: "a", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, StartLine: 1, StartCol: 10, BindingKind: basetypes.ImportBindingKindNamed},
		{RawImportPath: "pkg", ImportPath: "pkg", LocalName: "b", ImportedName: "b", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, StartLine: 1, StartCol: 10, BindingKind: basetypes.ImportBindingKindNamed},
		{RawImportPath: "pkg", ImportPath: "pkg", LocalName: "c", ImportedName: "c", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, StartLine: 1, StartCol: 30, BindingKind: basetypes.ImportBindingKindNamed},
	})
	if err != nil {
		t.Fatal(err)
	}
	if facts[0].ImportSiteID != facts[1].ImportSiteID || facts[1].ImportSiteID == facts[2].ImportSiteID {
		t.Fatalf("site identities=%q,%q,%q", facts[0].ImportSiteID, facts[1].ImportSiteID, facts[2].ImportSiteID)
	}
}

func TestNormalizeImportBindingFactsRejectsMissingFilePath(t *testing.T) {
	_, err := NormalizeImportBindingFacts("", []basetypes.ImportBindingFact{{
		RawImportPath: "pkg", ImportPath: "pkg", LocalName: "pkg",
		UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, BindingKind: basetypes.ImportBindingKindPackage,
	}})
	if err == nil {
		t.Fatal("expected missing file path error")
	}
}

func TestNormalizeImportBindingFactsRejectsInvalidFacts(t *testing.T) {
	_, err := NormalizeImportBindingFacts("main.go", []basetypes.ImportBindingFact{{ImportPath: "pkg", ImportedName: "Run", BindingKind: basetypes.ImportBindingKindNamed}})
	if err == nil {
		t.Fatal("expected named import local-name validation error")
	}
}

func TestNormalizeImportBindingFactsRejectsLocalConflict(t *testing.T) {
	_, err := NormalizeImportBindingFacts("main.go", []basetypes.ImportBindingFact{
		{ImportPath: "one", LocalName: "alias", ImportedName: "a", BindingKind: basetypes.ImportBindingKindNamed},
		{ImportPath: "two", LocalName: "alias", ImportedName: "b", BindingKind: basetypes.ImportBindingKindNamed},
	})
	if err == nil {
		t.Fatal("expected local binding conflict")
	}
}

func TestNormalizeImportBindingFactsDefaultsMetadata(t *testing.T) {
	facts, err := NormalizeImportBindingFacts("main.go", []basetypes.ImportBindingFact{{
		RawImportPath: "sdk", ImportPath: "sdk", LocalName: "client", ImportedName: "default",
		UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, BindingKind: basetypes.ImportBindingKindDefault,
	}})
	if err != nil || len(facts) != 1 {
		t.Fatalf("facts=%+v err=%v", facts, err)
	}
	if facts[0].ResolutionSource != basetypes.ImportBindingSourceParserHeuristic || facts[0].Origin != basetypes.OriginASTResolved {
		t.Fatalf("defaults=%+v", facts[0])
	}
}

func TestNormalizeImportBindingFactsAllowsBindinglessImports(t *testing.T) {
	facts, err := NormalizeImportBindingFacts("main.go", []basetypes.ImportBindingFact{
		{RawImportPath: "pkg/setup", ImportPath: "pkg/setup", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule}, BindingKind: basetypes.ImportBindingKindSideEffect},
		{RawImportPath: "expression", BindingKind: basetypes.ImportBindingKindDynamic},
	})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, fact := range facts {
		kinds[fact.BindingKind] = true
	}
	if len(facts) != 2 || !kinds[basetypes.ImportBindingKindSideEffect] || !kinds[basetypes.ImportBindingKindDynamic] {
		t.Fatalf("facts=%+v", facts)
	}
}
