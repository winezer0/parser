package stdlibglobal

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestBuildCandidatesAndSnapshot(t *testing.T) {
	Build([]Global{{
		Language: basetypes.LanguageTypeScript, PackagePath: "node:child_process",
		Name: "exec", Kind: basetypes.KindFunction, Visibility: VisibilityImported,
	}})
	candidates := Candidates(basetypes.LanguageTypeScript, "exec", basetypes.KindFunction)
	if len(candidates) != 1 || candidates[0].PackagePath != "child_process" || candidates[0].CanonicalName != "child_process.exec" {
		t.Fatalf("Candidates() = %#v", candidates)
	}
	if len(Snapshot()) != 1 {
		t.Fatalf("Snapshot() = %#v", Snapshot())
	}
	global, ok := Lookup(basetypes.LanguageTypeScript, "node:child_process", "exec")
	if !ok || global.Kind != basetypes.KindFunction {
		t.Fatalf("Lookup() = %#v, %v", global, ok)
	}
}

func TestCanonicalPackagePath(t *testing.T) {
	if got := CanonicalPackagePath(basetypes.LanguageJavaScript, "node:fs"); got != "fs" {
		t.Fatalf("CanonicalPackagePath() = %q, want fs", got)
	}
}
