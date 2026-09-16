package basetypes

import (
	"testing"
)

func TestProjectCollapsesOrdinaryBindingsWithoutLeakingOneName(t *testing.T) {
	got := Project([]Binding{
		{FilePath: "src\\main.ts", ImportSiteID: "site", ImportPath: "pkg", LocalName: "B", TargetUnitID: "unit", CandidateUnitIDs: []string{"z"}, BindingKind: ImportBindingKindNamed, ResolutionState: ResolutionResolved, StartLine: 2},
		{FilePath: "src/main.ts", ImportSiteID: "site", ImportPath: "pkg", LocalName: "A", TargetUnitID: "unit", CandidateUnitIDs: []string{"a"}, BindingKind: ImportBindingKindNamed, ResolutionState: ResolutionResolved, StartLine: 2},
	})
	if len(got) != 1 || got[0].Kind != RelationImports || got[0].LocalName != "" || got[0].ImportedName != "" {
		t.Fatalf("relation = %#v", got)
	}
	if got[0].TargetUnitID != "unit" || len(got[0].CandidateUnitIDs) != 2 || got[0].CandidateUnitIDs[0] != "a" {
		t.Fatalf("aggregated target evidence = %#v", got[0])
	}
}

func TestProjectMakesConflictingTargetsAmbiguous(t *testing.T) {
	got := Project([]Binding{
		{ImportSiteID: "site", ImportPath: "pkg", TargetUnitID: "b", ResolutionState: ResolutionResolved},
		{ImportSiteID: "site", ImportPath: "pkg", TargetUnitID: "a", ResolutionState: ResolutionResolved},
	})
	if len(got) != 1 || got[0].TargetUnitID != "" || got[0].ResolutionState != ResolutionAmbiguous {
		t.Fatalf("relation = %#v", got)
	}
	if len(got[0].CandidateUnitIDs) != 2 || got[0].CandidateUnitIDs[0] != "a" {
		t.Fatalf("candidates = %#v", got[0].CandidateUnitIDs)
	}
}

func TestProjectDoesNotReportResolvedWithoutConsistentTarget(t *testing.T) {
	got := Project([]Binding{{ImportSiteID: "site", ImportPath: "pkg", ResolutionState: ResolutionResolved}})
	if len(got) != 1 || got[0].ResolutionState != ResolutionUnresolved {
		t.Fatalf("relation = %#v", got)
	}
}

func TestProjectPreservesReExportSymbolIdentity(t *testing.T) {
	got := Project([]Binding{
		{ImportSiteID: "site", ImportPath: "pkg", ImportedName: "a", ExportedName: "x", BindingKind: ImportBindingKindReExport, ResolutionState: ResolutionUnresolved},
		{ImportSiteID: "site", ImportPath: "pkg", ImportedName: "b", ExportedName: "y", BindingKind: ImportBindingKindReExport, ResolutionState: ResolutionUnresolved},
	})
	if len(got) != 2 || got[0].Kind != RelationReExports || got[1].ExportedName != "y" {
		t.Fatalf("relations = %#v", got)
	}
}

func TestProjectKeepsLanguagesIsolated(t *testing.T) {
	got := Project([]Binding{
		{FilePath: "src/main", Language: LanguageJavaScript, ImportSiteID: "site", ImportPath: "pkg"},
		{FilePath: "src/main", Language: LanguageTypeScript, ImportSiteID: "site", ImportPath: "pkg"},
	})
	if len(got) != 2 || got[0].Language == got[1].Language {
		t.Fatalf("relations = %#v", got)
	}
}
