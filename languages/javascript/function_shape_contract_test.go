package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSExportAndMemberModifiersPreserveSignature checks callable declarations.
func TestJSExportAndMemberModifiersPreserveSignature(t *testing.T) {
	source := []byte("export function run(value) { return value; }\n" +
		"class Box {\n" +
		"  static build(value) { return new Box(); }\n" +
		"  #secret(value) { return value; }\n" +
		"}\n")
	result, err := NewJavaScriptExtractor().Extract("modifiers.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var exported, static, private *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			exported = node
		}
		if node.Kind == basetypes.KindMethod && node.Name == "build" {
			static = node
		}
		if node.Kind == basetypes.KindMethod && node.Name == "#secret" {
			private = node
		}
	}
	if exported == nil || exported.Meta[basetypes.MetaIsExported] != true || exported.ArgCount == nil || !exported.ArgCount.Contains(1) {
		t.Errorf("exported run = %#v", exported)
	}
	if static == nil || static.Meta[basetypes.MetaIsStatic] != true || static.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPublic || static.ArgCount == nil || !static.ArgCount.Contains(1) {
		t.Errorf("static build = %#v", static)
	}
	if private == nil || private.Meta[basetypes.MetaVisibility] != basetypes.VisibilityPrivate || private.ArgCount == nil || !private.ArgCount.Contains(1) {
		t.Errorf("private secret = %#v", private)
	}
}

// TestJSDestructuredAndRestParametersKeepPositions checks callable parameter shape.
func TestJSDestructuredAndRestParametersKeepPositions(t *testing.T) {
	source := []byte("function collect({value}, [item], optional = 1, ...rest) { return value; }\n" +
		"const nested = ({name}, ...tail) => name;\n")
	result, err := NewJavaScriptExtractor().Extract("params.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"collect": {"{value}", "[item]", "optional", "...rest"},
		"nested":  {"{name}", "...tail"},
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction {
			continue
		}
		expected, ok := want[node.Name]
		if !ok {
			continue
		}
		actual, ok := node.Meta[basetypes.MetaParams].([]string)
		if !ok || len(actual) != len(expected) {
			t.Errorf("%s parameters = %#v, want %#v", node.Name, node.Meta[basetypes.MetaParams], expected)
			continue
		}
		for i, name := range expected {
			if actual[i] != name {
				t.Errorf("%s parameter %d = %q, want %q", node.Name, i+1, actual[i], name)
			}
		}
		if node.ArgCount == nil || !node.ArgCount.Contains(len(expected)) {
			t.Errorf("%s arity = %#v", node.Name, node.ArgCount)
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing callable signatures: %#v", want)
	}
}
