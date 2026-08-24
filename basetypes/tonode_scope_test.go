package basetypes

import "testing"

func TestRescopeToNodeIDPreservesExtensions(t *testing.T) {
	id := ToNode{
		NodeKind: KindMethod, Name: "", Method: "Run", FilePath: "worker.go",
		StartLine: 7, StartCol: 2, PkgName: "pkg", TypeName: "Worker",
		ImportType: ImportTypeModule, Alias: "w", Version: "v1", ScopeID: "old",
		Language: LanguageGo, IsResolved: true,
	}.ToNodeID()

	got := ParseToNode(RescopeToNodeID(id, "new"))
	if got.ID == "" || got.ScopeID != "new" {
		t.Fatalf("rescoping failed: %#v", got)
	}
	if got.Method != "Run" || got.ImportType != ImportTypeModule || got.Alias != "w" || got.Version != "v1" {
		t.Fatalf("ToNode extensions were lost: %#v", got)
	}
}

func TestRescopeToNodeIDRejectsOpaqueID(t *testing.T) {
	if got := RescopeToNodeID("legacy-node", "scope"); got != "" {
		t.Fatalf("opaque ID was res-coped: %q", got)
	}
}

func TestToNodeSymbolNamePrefersMethod(t *testing.T) {
	if got := (ToNode{Name: "Receiver.Run", Method: "Run"}).SymbolName(); got != "Run" {
		t.Fatalf("SymbolName = %q, want Run", got)
	}
	if got := (ToNode{Name: "Run"}).SymbolName(); got != "Run" {
		t.Fatalf("SymbolName fallback = %q, want Run", got)
	}
}
