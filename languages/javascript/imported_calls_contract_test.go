package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSImportedConstructorFunctionAndNamespaceCallsKeepBindings checks import consumers.
func TestJSImportedConstructorFunctionAndNamespaceCallsKeepBindings(t *testing.T) {
	source := []byte("import Client from './client.js';\n" +
		"import { encode as enc } from './codec.js';\n" +
		"import * as api from './api.js';\n" +
		"function run(value) { const client = new Client(value); enc(value); api.send(value); }\n")
	result, err := NewJavaScriptExtractor().Extract("imports_calls.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"instantiates:default": "./client.js", "calls:encode": "./codec.js", "calls:send": "./api.js"}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls && edge.Kind != basetypes.EdgeInstantiates {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		name := target.Name
		if target.Method != "" {
			name = target.Method
		}
		key := string(edge.Kind) + ":" + name
		path, ok := want[key]
		if !ok {
			continue
		}
		seen[key]++
		if edge.Line != 4 || target.PkgName != path || target.IsResolved || edge.Meta[basetypes.MetaImportPath] != path || !target.ArgCount.Contains(1) {
			t.Errorf("imported %s edge = %#v", key, edge)
		}
	}
	for key := range want {
		if seen[key] != 1 {
			t.Errorf("%s edges = %d, want 1", key, seen[key])
		}
	}
}
