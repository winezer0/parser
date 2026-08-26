package testparser

import (
	"encoding/json"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

// TestDynamicDispatchMatrix is the parser-side baseline for supported bounded
// dynamic call syntax across every registered language extractor.
func TestDynamicDispatchMatrix(t *testing.T) {
	cases := []struct {
		name      string
		path      string
		src       string
		mechanism basetypes.DynamicCallMechanism
		key       string
		keyKind   basetypes.DynamicKeyKind
	}{
		{name: "c-symbol", path: "lookup.c", src: `void load(void *h) { dlsym(h, "run"); }`, mechanism: basetypes.DynamicMechanismSymbolLookup, key: "run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "cpp-symbol", path: "lookup.cpp", src: `void load(void *h) { dlsym(h, "run"); }`, mechanism: basetypes.DynamicMechanismSymbolLookup, key: "run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "csharp-reflection", path: "lookup.cs", src: `using System;
class Demo {
  void InvokeIt(Type type, object value) {
    type.GetMethod("Run").Invoke(value, null);
  }
}`, mechanism: basetypes.DynamicMechanismReflection, key: "Run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "go-reflection", path: "lookup.go", src: `package p
import "reflect"
func run(v reflect.Value) { v.MethodByName("Run").Call() }`, mechanism: basetypes.DynamicMechanismReflection, key: "Run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "java-reflection", path: "Lookup.java", src: `class Lookup {
  void invoke(Class<?> type, Object value) {
    type.getMethod("run").invoke(value);
  }
}`, mechanism: basetypes.DynamicMechanismReflection, key: "run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "javascript-property", path: "lookup.js", src: `function run(service) { service["save"](); }`, mechanism: basetypes.DynamicMechanismDynamicProperty, key: "save", keyKind: basetypes.DynamicKeyLiteral},
		{name: "kotlin-reflection", path: "lookup.kt", src: `class Runner { fun run() {} }
fun invoke(value: Any, target: Any) {
  value.javaClass.getDeclaredMethod("run").invoke(target)
}`, mechanism: basetypes.DynamicMechanismReflection, key: "run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "php-callback", path: "lookup.php", src: `<?php
function run() {}
function invoke() { call_user_func("run"); }`, mechanism: basetypes.DynamicMechanismFunctionPointer, key: "run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "python-property", path: "lookup.py", src: `def run(obj):
    obj["save"]()`, mechanism: basetypes.DynamicMechanismDynamicProperty, key: "save", keyKind: basetypes.DynamicKeyLiteral},
		{name: "rust-symbol", path: "lookup.rs", src: `fn invoke(lib: &Library) {
  let symbol = lib.get::<unsafe extern "C" fn()>(b"run").unwrap();
  symbol.call();
}`, mechanism: basetypes.DynamicMechanismSymbolLookup, key: "run", keyKind: basetypes.DynamicKeyLiteral},
		{name: "typescript-property", path: "lookup.ts", src: `function run(service: any) { service["save"](); }`, mechanism: basetypes.DynamicMechanismDynamicProperty, key: "save", keyKind: basetypes.DynamicKeyLiteral},
	}
	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	baseline := make(map[string]basetypes.DynamicDispatchMetrics, len(cases))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language detection failed for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("missing extractor for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			metrics := basetypes.MeasureDynamicDispatch(result.Edges)
			baseline[tc.name] = metrics
			if metrics.DynamicEdgeCount == 0 {
				t.Fatalf("dynamic metrics = %+v", metrics)
			}
			for _, edge := range result.Edges {
				fact := basetypes.DynamicCallFactFromEdge(edge)
				if fact.Mechanism != tc.mechanism {
					continue
				}
				if edge.Kind != basetypes.EdgeCalls || !basetypes.IsUnresolvedTarget(edge.To) || edge.Origin != basetypes.OriginSpeculative {
					t.Fatalf("dynamic edge = %+v", edge)
				}
				if fact.Key != tc.key || fact.KeyKind != tc.keyKind {
					t.Fatalf("dynamic fact = %+v", fact)
				}
				return
			}
			t.Fatalf("missing mechanism %q in metrics %+v", tc.mechanism, metrics)
		})
	}
	encoded, err := json.Marshal(baseline)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("dynamic_dispatch_baseline=%s", encoded)
}
