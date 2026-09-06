package tsemitter

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestNodeEmitterApplyImportContext(t *testing.T) {
	em := NewNodeEmitter(NodeEmitterConfig{
		Context: &basetypes.ParserContext{
			Module: &basetypes.ModuleContext{
				ModuleName:    "current-module",
				Dependencies:  map[string]string{"requests": "2.0.0"},
				WorkspacePkgs: map[string]bool{"src/app": true},
				PathAliases:   map[string]string{"@app": "src/app"},
			},
		},
	})

	path, source := em.ApplyImportContext("@app/service", basetypes.ModuleUnknown)
	if path != "src/app/service" || source != basetypes.ModuleLocalProject {
		t.Fatalf("ApplyImportContext alias = (%q, %q), want (%q, %q)", path, source, "src/app/service", basetypes.ModuleLocalProject)
	}

	path, source = em.ApplyImportContext("requests.sessions", basetypes.ModuleStandardLibrary)
	if path != "requests.sessions" || source != basetypes.ModuleDependency {
		t.Fatalf("ApplyImportContext dep = (%q, %q), want (%q, %q)", path, source, "requests.sessions", basetypes.ModuleDependency)
	}
	dependencyHint := em.ImportCodeUnitHint(basetypes.LanguagePython, "requests.sessions", "get", basetypes.ImportBindingKindNamed)
	if dependencyHint.ModuleID != "requests" || dependencyHint.UnitKind != basetypes.CodeUnitKindModule {
		t.Fatalf("dependency hint = %+v", dependencyHint)
	}
	localHint := em.ImportCodeUnitHint(basetypes.LanguageTypeScript, "./service", "default", basetypes.ImportBindingKindDefault)
	if localHint.ModuleID != "current-module" || localHint.LogicalPath != "service" {
		t.Fatalf("local hint = %+v", localHint)
	}
}
