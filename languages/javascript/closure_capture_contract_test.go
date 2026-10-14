package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSClosureCapturesOnlyExternalBindings checks lexical capture boundaries.
func TestJSClosureCapturesOnlyExternalBindings(t *testing.T) {
	source := []byte("function outer(prefix, obj) {\n" +
		"  const fn = (value) => { const own = value; return prefix + own + Math.abs(value) + obj.field; };\n" +
		"  return fn;\n" +
		"}\n")
	result, err := NewJavaScriptExtractor().Extract("captures.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"prefix": false, "obj": false}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCaptures {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected captured name %q at line %d", name, edge.Line)
			continue
		}
		want[name] = true
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("missing capture %q", name)
		}
	}
}
