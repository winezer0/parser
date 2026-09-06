package basetypes

import "testing"

func TestUniqueImportBindingForLocalName(t *testing.T) {
	tests := []struct {
		name      string
		facts     []ImportBindingFact
		localName string
		wantPath  string
		want      bool
	}{
		{name: "unique", facts: []ImportBindingFact{{ImportPath: "./a", LocalName: "api", ImportedName: "*"}}, localName: "api", wantPath: "./a", want: true},
		{name: "duplicate same target", facts: []ImportBindingFact{{ImportPath: "./a", LocalName: "api", ImportedName: "*"}, {ImportPath: "./a", LocalName: "api", ImportedName: "*"}}, localName: "api", wantPath: "./a", want: true},
		{name: "conflict", facts: []ImportBindingFact{{ImportPath: "./a", LocalName: "api", ImportedName: "*"}, {ImportPath: "./b", LocalName: "api", ImportedName: "*"}}, localName: "api", want: false},
		{name: "missing", facts: []ImportBindingFact{{ImportPath: "./a", LocalName: "api", ImportedName: "*"}}, localName: "other", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := UniqueImportBindingForLocalName(test.facts, test.localName)
			if ok != test.want || got.ImportPath != test.wantPath {
				t.Fatalf("binding = %#v, found = %v, want path %q, found %v", got, ok, test.wantPath, test.want)
			}
		})
	}
}

func TestNormalizeImportBindingFactsAssignsStableOrdinals(t *testing.T) {
	facts, err := NormalizeImportBindingFacts([]ImportBindingFact{
		{RawImportPath: "pkg", ImportPath: "pkg", LocalName: "b", ImportedName: "b", UnitHint: CodeUnitHint{UnitKind: CodeUnitKindModule}, StartLine: 1, BindingKind: ImportBindingKindNamed},
		{RawImportPath: "pkg", ImportPath: "pkg", LocalName: "a", ImportedName: "a", UnitHint: CodeUnitHint{UnitKind: CodeUnitKindModule}, StartLine: 1, BindingKind: ImportBindingKindNamed},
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
	facts, err := NormalizeImportBindingFacts([]ImportBindingFact{{RawImportPath: "sdk", ImportPath: "sdk", LocalName: "client", ImportedName: "default", UnitHint: CodeUnitHint{UnitKind: CodeUnitKindModule}, BindingKind: ImportBindingKindDefault}})
	if err != nil || len(facts) != 1 {
		t.Fatalf("facts=%+v err=%v", facts, err)
	}
	if facts[0].BindingKind != ImportBindingKindDefault || facts[0].ResolutionSource != ImportBindingSourceParserHeuristic || facts[0].Origin != OriginASTResolved {
		t.Fatalf("defaults=%+v", facts[0])
	}
}

func TestNormalizeImportBindingFactsAllowsBindinglessImports(t *testing.T) {
	facts, err := NormalizeImportBindingFacts([]ImportBindingFact{
		{RawImportPath: "pkg/setup", ImportPath: "pkg/setup", UnitHint: CodeUnitHint{UnitKind: CodeUnitKindModule}, BindingKind: ImportBindingKindSideEffect},
		{RawImportPath: "expression", BindingKind: ImportBindingKindDynamic},
	})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, fact := range facts {
		kinds[fact.BindingKind] = true
	}
	if len(facts) != 2 || !kinds[ImportBindingKindSideEffect] || !kinds[ImportBindingKindDynamic] {
		t.Fatalf("facts=%+v", facts)
	}
}

func TestNormalizeImportBindingFactsRequiresLocalNameForNamedImport(t *testing.T) {
	_, err := NormalizeImportBindingFacts([]ImportBindingFact{{ImportPath: "pkg", ImportedName: "Run", BindingKind: ImportBindingKindNamed}})
	if err == nil {
		t.Fatal("expected named import local-name validation error")
	}
}
