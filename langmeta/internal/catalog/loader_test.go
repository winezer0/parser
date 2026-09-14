package catalog

import (
	"testing"
	"testing/fstest"

	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

func TestLoadCallableSpecs(t *testing.T) {
	files := fstest.MapFS{
		"data_go.yaml": &fstest.MapFile{Data: []byte("schema_version: 1\nsymbols:\n  - package: net/http\n    name: Get\n    kind: function\n")},
	}
	specs, err := LoadCallableSpecs(files, "data_*.yaml")
	if err != nil {
		t.Fatalf("LoadCallableSpecs() error = %v", err)
	}
	if len(specs) != 1 || specs[0].Kind != "function" || specs[0].Package != "net/http" || specs[0].Name != "Get" {
		t.Fatalf("LoadCallableSpecs() = %#v, want one net/http.Get function", specs)
	}
}

func TestLoadLanguageCatalogDecodesPackageRulesAndCallablesTogether(t *testing.T) {
	files := fstest.MapFS{
		"data_python.yaml": &fstest.MapFile{Data: []byte("schema_version: 1\nnormalization: top_level\npackage_rules:\n  - pattern: os\n    match: prefix\nsymbols:\n  - package: os\n    name: getcwd\n    kind: function\n")},
	}
	catalogs, err := LoadLanguageCatalog(files, "data_*.yaml")
	if err != nil {
		t.Fatalf("LoadLanguageCatalog() error = %v", err)
	}
	if len(catalogs) != 1 || catalogs[0].Language != "python" || catalogs[0].Normalization != "top_level" || len(catalogs[0].PackageRules) != 1 || len(catalogs[0].Callables) != 1 {
		t.Fatalf("LoadLanguageCatalog() = %#v, want one normalized catalog with one rule and callable", catalogs)
	}
	rules, err := LoadPackageRules(files, "data_*.yaml")
	if err != nil || len(rules) != 1 || len(rules["python"].Rules) != 1 {
		t.Fatalf("LoadPackageRules() = %#v, %v; want one language with one rule", rules, err)
	}
}

func TestLoadCallableFallbackSpecs(t *testing.T) {
	files := fstest.MapFS{
		"fallback_go.yaml": &fstest.MapFile{Data: []byte("schema_version: 1\ncallable_fallbacks:\n  - package: net/http\n    kind: function\n")},
	}
	fallbacks, err := LoadCallableFallbackSpecs(files, "fallback_*.yaml")
	if err != nil {
		t.Fatalf("LoadCallableFallbackSpecs() error = %v", err)
	}
	if len(fallbacks) != 1 {
		t.Fatalf("LoadCallableFallbackSpecs() = %#v, want one callable fallback", fallbacks)
	}
	fallback := fallbacks[0]
	if fallback.Language != "go" || fallback.Package != "net/http" || fallback.Kind != "function" {
		t.Fatalf("callable fallback = %#v", fallback)
	}
}

func TestLoadCallableFallbackSpecsRejectsExactSymbolFields(t *testing.T) {
	files := fstest.MapFS{
		"fallback_go.yaml": &fstest.MapFile{Data: []byte("schema_version: 1\nsymbols: []\n")},
	}
	if _, err := LoadCallableFallbackSpecs(files, "fallback_*.yaml"); err == nil {
		t.Fatal("fallback catalog must reject exact symbol fields")
	}
}

func TestGroupCallables(t *testing.T) {
	specs := []metaconfig.CallableSpec{
		{Kind: metaconfig.CallableFunction},
		{Kind: metaconfig.CallableFactory},
		{Kind: metaconfig.CallableMethod},
	}
	groups := GroupCallables(specs)
	if len(groups.Functions) != 1 || len(groups.Factories) != 1 || len(groups.Methods) != 1 {
		t.Fatalf("GroupCallables() = %#v, want one item per group", groups)
	}
}

func TestLanguageFromDataFilename(t *testing.T) {
	tests := []struct {
		name    string
		want    string
		wantErr bool
	}{
		{name: "data_python.yaml", want: "python"},
		{name: "python.yaml", wantErr: true},
		{name: "data_.yaml", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := LanguageFromDataFilename(test.name)
			if test.wantErr {
				if err == nil {
					t.Fatalf("LanguageFromDataFilename(%q) error = nil", test.name)
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("LanguageFromDataFilename(%q) = %q, %v; want %q", test.name, got, err, test.want)
			}
		})
	}
}

func TestLoadCallableSpecsRejectsUnknownFields(t *testing.T) {
	files := fstest.MapFS{
		"data_go.yaml": &fstest.MapFile{Data: []byte("schema_version: 1\nsymbols:\n  - package: net/http\n    name: Get\n    kind: function\n    unexpected: true\n")},
	}
	if _, err := LoadCallableSpecs(files, "data_*.yaml"); err == nil {
		t.Fatal("unknown catalog fields must be rejected")
	}
}
