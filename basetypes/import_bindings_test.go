package basetypes

import "testing"

func TestNormalizeImportBindingFactsAssignsStableOrdinals(t *testing.T) {
	facts, err := NormalizeImportBindingFacts([]ImportBindingFact{
		{ImportPath: "pkg", LocalName: "b", ImportedName: "b", StartLine: 1},
		{ImportPath: "pkg", LocalName: "a", ImportedName: "a", StartLine: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 2 || facts[0].LocalName != "a" || facts[0].BindingOrdinal != 0 || facts[1].LocalName != "b" || facts[1].BindingOrdinal != 1 {
		t.Fatalf("facts=%+v", facts)
	}
}

func TestNormalizeImportBindingFactsRejectsLocalConflict(t *testing.T) {
	_, err := NormalizeImportBindingFacts([]ImportBindingFact{
		{ImportPath: "one", LocalName: "alias", ImportedName: "a"},
		{ImportPath: "two", LocalName: "alias", ImportedName: "b"},
	})
	if err == nil {
		t.Fatal("expected local binding conflict")
	}
}

func TestNormalizeImportBindingFactsDefaultsMetadata(t *testing.T) {
	facts, err := NormalizeImportBindingFacts([]ImportBindingFact{{ImportPath: "sdk", LocalName: "client", ImportedName: "default"}})
	if err != nil || len(facts) != 1 {
		t.Fatalf("facts=%+v err=%v", facts, err)
	}
	if facts[0].BindingKind != ImportBindingKindParser || facts[0].ResolutionSource != ImportBindingSourceParserHeuristic || facts[0].Confidence != ImportBindingConfidenceExact {
		t.Fatalf("defaults=%+v", facts[0])
	}
}
