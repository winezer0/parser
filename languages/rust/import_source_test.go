package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestImportSourceClassification(t *testing.T) {
	tests := []struct {
		name string
		path string
		want basetypes.ModuleClass
	}{
		{name: "crate", path: "crate::mod::Thing", want: basetypes.ModuleLocalProject},
		{name: "std", path: "std::io", want: basetypes.ModuleStandardLibrary},
		{name: "unknown", path: "serde::Deserialize", want: basetypes.ModuleUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rustImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRustImportSourceFromParserContext(t *testing.T) {
	src := []byte(`use serde::Deserialize;
fn main() {}
`)
	pc := &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			Dependencies: map[string]string{"serde": "1.0.0"},
		},
	}
	result, err := NewRustExtractor().Run("main.rs", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ModuleClass != basetypes.ModuleDependency {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}

func TestRustImportHintsCarryCargoTargetIdentity(t *testing.T) {
	const binTargetID = "bin\x00sample_app\x00src/main.rs"
	const libTargetID = "lib\x00sample_api\x00src/lib.rs"
	source := []byte("mod local;\nuse crate::service::Client;\nuse sample_api::service::Client as ApiClient;\n")
	context := &basetypes.ParserContext{Module: &basetypes.ModuleContext{
		Language: basetypes.LanguageRust, ModuleName: "sample-app",
		RustCrateName: "sample_app", RustCrateTargetID: binTargetID,
		RustCrateTargetState: basetypes.RustCrateTargetResolved,
		RustLibraryCrateName: "sample_api", RustLibraryTargetID: libTargetID,
	}}
	result, err := NewRustExtractor().Run("src/main.rs", source, context)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ path, want string }{
		{"local", binTargetID},
		{"crate::service", binTargetID},
		{"sample_api::service", libTargetID},
	} {
		found := false
		for _, binding := range result.ImportBindingFacts {
			if binding.ImportPath == test.path {
				found = true
				if binding.UnitHint.ModuleID != test.want {
					t.Fatalf("%s target module ID = %q, want %q", test.path, binding.UnitHint.ModuleID, test.want)
				}
			}
		}
		if !found {
			t.Fatalf("import binding %q not found: %#v", test.path, result.ImportBindingFacts)
		}
	}
}

func TestRustGroupedAndWildcardImportsProduceStructuredBindings(t *testing.T) {
	src := []byte(`use std::{io::Read, fs::File};
use serde::*;
fn main() {}
`)
	result, err := NewRustExtractor().Run("main.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, fact := range result.ImportBindingFacts {
		seen[fact.ImportPath+"/"+fact.ImportedName] = true
	}
	for _, key := range []string{"std::io/Read", "std::fs/File", "serde/*"} {
		if !seen[key] {
			t.Fatalf("missing structured Rust import %q: %#v", key, result.ImportBindingFacts)
		}
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportedName == "*" && fact.BindingKind != basetypes.ImportBindingKindWildcard {
			t.Fatalf("wildcard binding kind = %#v", fact)
		}
	}
}

// TestRustNestedUseGroupsPreserveAliasesAndNamespaces checks parser-owned import details.
func TestRustNestedUseGroupsPreserveAliasesAndNamespaces(t *testing.T) {
	infos := parseRustUses("use crate::{api::{Client as ApiClient, self}, model::*};")
	seen := map[string]rustUseInfo{}
	for _, info := range infos {
		seen[info.path] = info
	}
	client, ok := seen["crate::api::Client"]
	if !ok || client.alias != "ApiClient" || client.displayName != "ApiClient" || client.bindingKind != basetypes.ImportBindingKindNamed || client.source != basetypes.ModuleLocalProject {
		t.Fatalf("client=%+v infos=%v", client, infos)
	}
	namespace, ok := seen["crate::api"]
	if !ok || namespace.importedName != "api" || namespace.bindingKind != basetypes.ImportBindingKindNamespace {
		t.Fatalf("namespace=%+v infos=%v", namespace, infos)
	}
	wildcard, ok := seen["crate::model::*"]
	if !ok || wildcard.importedName != "*" || wildcard.bindingKind != basetypes.ImportBindingKindWildcard {
		t.Fatalf("wildcard=%+v infos=%v", wildcard, infos)
	}
	if got := parseRustUses("use ;"); got != nil {
		t.Fatalf("empty import=%v", got)
	}
}
