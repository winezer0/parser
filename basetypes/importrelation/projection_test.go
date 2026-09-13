package importrelation

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestProjectCollapsesOrdinaryBindingsWithoutLeakingOneName(t *testing.T) {
	got := Project([]Binding{
		{FilePath: "src\\main.ts", ImportSiteID: "site", ImportPath: "pkg", LocalName: "B", TargetUnitID: "unit", CandidateUnitIDs: []string{"z"}, BindingKind: basetypes.ImportBindingKindNamed, ResolutionState: basetypes.ResolutionResolved, StartLine: 2},
		{FilePath: "src/main.ts", ImportSiteID: "site", ImportPath: "pkg", LocalName: "A", TargetUnitID: "unit", CandidateUnitIDs: []string{"a"}, BindingKind: basetypes.ImportBindingKindNamed, ResolutionState: basetypes.ResolutionResolved, StartLine: 2},
	})
	if len(got) != 1 || got[0].LocalName != "" || got[0].ImportedName != "" || got[0].BindingKind != BindingKindOrdinary {
		t.Fatalf("relation = %#v", got)
	}
	if got[0].TargetUnitID != "unit" || len(got[0].CandidateUnitIDs) != 2 || got[0].CandidateUnitIDs[0] != "a" {
		t.Fatalf("aggregated target evidence = %#v", got[0])
	}
}

func TestProjectMakesConflictingTargetsAmbiguous(t *testing.T) {
	got := Project([]Binding{
		{ImportSiteID: "site", ImportPath: "pkg", TargetUnitID: "b", ResolutionState: basetypes.ResolutionResolved},
		{ImportSiteID: "site", ImportPath: "pkg", TargetUnitID: "a", ResolutionState: basetypes.ResolutionResolved},
	})
	if len(got) != 1 || got[0].TargetUnitID != "" || got[0].ResolutionState != basetypes.ResolutionAmbiguous {
		t.Fatalf("relation = %#v", got)
	}
	if len(got[0].CandidateUnitIDs) != 2 || got[0].CandidateUnitIDs[0] != "a" {
		t.Fatalf("candidates = %#v", got[0].CandidateUnitIDs)
	}
}

func TestProjectDoesNotReportResolvedWithoutConsistentTarget(t *testing.T) {
	got := Project([]Binding{{ImportSiteID: "site", ImportPath: "pkg", ResolutionState: basetypes.ResolutionResolved}})
	if len(got) != 1 || got[0].ResolutionState != basetypes.ResolutionUnresolved {
		t.Fatalf("relation = %#v", got)
	}
}

func TestProjectPreservesReExportSymbolIdentity(t *testing.T) {
	got := Project([]Binding{
		{ImportSiteID: "site", ImportPath: "pkg", ImportedName: "a", ExportedName: "x", BindingKind: basetypes.ImportBindingKindReExport, ResolutionState: basetypes.ResolutionUnresolved},
		{ImportSiteID: "site", ImportPath: "pkg", ImportedName: "b", ExportedName: "y", BindingKind: basetypes.ImportBindingKindReExport, ResolutionState: basetypes.ResolutionUnresolved},
	})
	if len(got) != 2 || got[0].Kind != KindReExport || got[1].ExportedName != "y" {
		t.Fatalf("relations = %#v", got)
	}
}

func TestProjectKeepsLanguagesIsolated(t *testing.T) {
	got := Project([]Binding{
		{FilePath: "src/main", Language: basetypes.LanguageJavaScript, ImportSiteID: "site", ImportPath: "pkg"},
		{FilePath: "src/main", Language: basetypes.LanguageTypeScript, ImportSiteID: "site", ImportPath: "pkg"},
	})
	if len(got) != 2 || got[0].Language == got[1].Language {
		t.Fatalf("relations = %#v", got)
	}
}
