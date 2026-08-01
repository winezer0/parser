package tsemitter

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestNodeEmitterApplyImportContext(t *testing.T) {
	em := &NodeEmitter{
		Context: &basetypes.ParserContext{
			Module: &basetypes.ModuleContext{
				Dependencies:  map[string]string{"requests": "2.0.0"},
				WorkspacePkgs: map[string]bool{"src/app": true},
				PathAliases:   map[string]string{"@app": "src/app"},
			},
		},
	}

	path, source := em.ApplyImportContext("@app/service", basetypes.SourceImport)
	if path != "src/app/service" || source != basetypes.SourceLocal {
		t.Fatalf("ApplyImportContext alias = (%q, %q), want (%q, %q)", path, source, "src/app/service", basetypes.SourceLocal)
	}

	path, source = em.ApplyImportContext("requests.sessions", basetypes.SourceStd)
	if path != "requests.sessions" || source != basetypes.SourceDep {
		t.Fatalf("ApplyImportContext dep = (%q, %q), want (%q, %q)", path, source, "requests.sessions", basetypes.SourceDep)
	}
}
