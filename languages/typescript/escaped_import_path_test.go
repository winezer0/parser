package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSEscapedImportPathDoesNotClaimModule checks unresolved import evidence.
func TestTSEscapedImportPathDoesNotClaimModule(t *testing.T) {
	src := []byte(`import { send as bad } from './li\x62';
import { send as good } from './lib';
function use() { bad(); good(); }`)
	result, err := NewTypeScriptExtractor().Extract("escaped-import.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 3 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "bad" || edge.Meta[basetypes.MetaImportLocalName] == "bad" {
			if target.PkgName != "" || target.ImportType != "" {
				t.Fatalf("escaped import claimed a module: %#v", target)
			}
			seen["bad"] = true
		}
		if target.Name == "send" && target.PkgName == "./lib" {
			seen["good"] = true
		}
	}
	if !seen["bad"] || !seen["good"] {
		t.Fatalf("missing call contrast: %v", seen)
	}
}

// TestTSEscapedModulePathsRemainUnconfirmed checks every import syntax boundary.
func TestTSEscapedModulePathsRemainUnconfirmed(t *testing.T) {
	src := []byte(`import './li\x62';
export { send } from './li\x62';
import('./li\x62');
import('./lib');`)
	result, err := NewTypeScriptExtractor().Extract("escaped-module-paths.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var dynamicUnknown, dynamicKnown bool
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "./li\\x62" {
			t.Fatalf("escaped path claimed as exact: %#v", fact)
		}
		if fact.BindingKind == basetypes.ImportBindingKindDynamic {
			if fact.RawImportPath == "'./li\\x62'" && (fact.ModuleClass != basetypes.ModuleUnknown || fact.UnitHint.LogicalPath != "") {
				t.Fatalf("unresolved dynamic import claimed module identity: %#v", fact)
			}
			dynamicUnknown = dynamicUnknown || fact.ImportPath == "" && fact.RawImportPath == "'./li\\x62'"
			dynamicKnown = dynamicKnown || fact.ImportPath == "./lib"
		}
	}
	if !dynamicUnknown || !dynamicKnown {
		t.Fatalf("dynamic import evidence = %#v", result.ImportBindingFacts)
	}
}
