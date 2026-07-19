package basetypes

import "testing"

func TestParserContextNormalizeImportPath(t *testing.T) {
	pc := &ParserContext{
		Module: &ModuleContext{
			PathAliases: map[string]string{
				"@":      "src",
				"@app":   "src/app",
				"App":    "Src\\App",
				"com":    "src/java/com",
				"@scope": "packages/scope",
			},
		},
	}

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "exact alias", input: "@app", expect: "src/app"},
		{name: "alias prefix", input: "@app/service/user", expect: "src/app/service/user"},
		{name: "longest alias wins", input: "@scope/core", expect: "packages/scope/core"},
		{name: "php namespace alias", input: "App\\Service\\User", expect: "Src\\App\\Service\\User"},
		{name: "java dotted alias", input: "com.example.User", expect: "src/java/com/example/User"},
		{name: "unknown alias", input: "@lib/service", expect: "@lib/service"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pc.NormalizeImportPath(tt.input); got != tt.expect {
				t.Fatalf("NormalizeImportPath() = %q, want %q", got, tt.expect)
			}
		})
	}
}

func TestParserContextClassifyImportSource(t *testing.T) {
	pc := &ParserContext{
		Module: &ModuleContext{
			Dependencies:  map[string]string{"github.com/acme/lib": "v1.0.0", "serde": "1.0.0"},
			WorkspacePkgs: map[string]bool{"internal/app": true, "com.example": true, "App\\Service": true},
		},
	}

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "workspace package", input: "internal/app", expect: SourceLocal},
		{name: "workspace package prefix", input: "internal/app/service", expect: SourceLocal},
		{name: "workspace dotted package", input: "com/example/User", expect: SourceLocal},
		{name: "workspace php namespace", input: "App\\Service\\User", expect: SourceLocal},
		{name: "dependency", input: "github.com/acme/lib", expect: SourceDep},
		{name: "dependency prefix", input: "github.com/acme/lib/subpkg", expect: SourceDep},
		{name: "dependency rust prefix", input: "serde::Deserialize", expect: SourceDep},
		{name: "unknown import", input: "net/http", expect: SourceImport},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pc.ClassifyImportSource(tt.input); got != tt.expect {
				t.Fatalf("ClassifyImportSource() = %q, want %q", got, tt.expect)
			}
		})
	}
}

func TestNodeEmitterApplyImportContext(t *testing.T) {
	em := &NodeEmitter{
		Context: &ParserContext{
			Module: &ModuleContext{
				Dependencies:  map[string]string{"requests": "2.0.0"},
				WorkspacePkgs: map[string]bool{"src/app": true},
				PathAliases:   map[string]string{"@app": "src/app"},
			},
		},
	}

	path, source := em.ApplyImportContext("@app/service", SourceImport)
	if path != "src/app/service" || source != SourceLocal {
		t.Fatalf("ApplyImportContext alias = (%q, %q), want (%q, %q)", path, source, "src/app/service", SourceLocal)
	}

	path, source = em.ApplyImportContext("requests.sessions", SourceStd)
	if path != "requests.sessions" || source != SourceDep {
		t.Fatalf("ApplyImportContext dep = (%q, %q), want (%q, %q)", path, source, "requests.sessions", SourceDep)
	}
}
