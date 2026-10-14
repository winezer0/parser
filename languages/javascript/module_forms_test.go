package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSReactNativeCallKeepsModuleEvidence checks native bridge calls.
func TestJSReactNativeCallKeepsModuleEvidence(t *testing.T) {
	source := []byte("const NativeModules = require('react-native').NativeModules;\n" +
		"const camera = NativeModules.CameraBridge;\n" +
		"function run(value) { camera.capture(value); NativeModules.CameraBridge.close(); }\n")
	result, err := NewJavaScriptExtractor().Extract("rn_bridge.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 3 || edge.Meta[basetypes.MetaRNModule] != "CameraBridge" {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		seen[target.Name]++
		if target.TypeName != "CameraBridge" || edge.Meta[basetypes.MetaBridge] != "rn" || basetypes.ToNodeFromID(edge.From).Name != "run" {
			t.Errorf("native call = %#v", edge)
		}
	}
	if seen["capture"] != 1 || seen["close"] != 1 {
		t.Errorf("native bridge calls = %#v", seen)
	}
}

// TestJSExportedVariablesAndSideEffectImportsKeepModuleFacts checks module syntax.
func TestJSExportedVariablesAndSideEffectImportsKeepModuleFacts(t *testing.T) {
	source := []byte("import './setup.js';\nexport const value = 1;\nexport let mutable = 2;\nvar old = 3;\n")
	result, err := NewJavaScriptExtractor().Extract("module_forms.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	variables := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindVariable {
			variables[node.Name]++
		}
	}
	for _, name := range []string{"value", "mutable", "old"} {
		if variables[name] != 1 {
			t.Errorf("top-level %s variable count = %d", name, variables[name])
		}
	}
	imports := 0
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "./setup.js" && fact.BindingKind == basetypes.ImportBindingKindSideEffect && fact.StartLine == 1 {
			imports++
		}
	}
	if imports != 1 {
		t.Errorf("side-effect import facts = %d", imports)
	}
}

// TestJSNamedImportedReceiverKeepsOriginalName checks an imported object's method call.
func TestJSNamedImportedReceiverKeepsOriginalName(t *testing.T) {
	source := []byte("import { service as svc } from './service.js';\nfunction run() { svc.send(); }\n")
	result, err := NewJavaScriptExtractor().Extract("named_receiver.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 2 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "send" {
			continue
		}
		seen++
		if target.TypeName != "service" || target.PkgName != "./service.js" || basetypes.ToNodeFromID(edge.From).Name != "run" {
			t.Errorf("named import method call = %#v", edge)
		}
	}
	if seen != 1 {
		t.Errorf("named imported method calls = %d", seen)
	}
}

// TestJSStringNamedImportPreservesExportName checks quoted import specifiers.
func TestJSStringNamedImportPreservesExportName(t *testing.T) {
	source := []byte("import { 'wire-name' as local } from './wire.js';\nfunction run() { local(); }\n")
	result, err := NewJavaScriptExtractor().Extract("string_import.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "./wire.js" && fact.LocalName == "local" {
			seen++
			if fact.ImportedName != "wire-name" || fact.BindingKind != basetypes.ImportBindingKindNamed {
				t.Errorf("quoted import binding = %+v", fact)
			}
		}
	}
	if seen != 1 {
		t.Errorf("quoted import bindings = %d", seen)
	}
}
