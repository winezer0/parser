package javascript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSDynamicMethodKeyDoesNotMaterializeField keeps computed writes unresolved.
func TestJSDynamicMethodKeyDoesNotMaterializeField(t *testing.T) {
	source := []byte(`class Box {
    x = 0;
    run(key) { this[key] = 1; this['x'] = 2; }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("dynamic_method.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var methodID, fieldID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "[key]" {
					t.Fatalf("dynamic key materialized as field: %#v", node)
				}
				if node.Kind == basetypes.KindMethod && node.Name == "run" {
					methodID = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "Box" {
					fieldID = node.ID
				}
			}
			if methodID == "" || fieldID == "" {
				t.Fatalf("missing method or declared field: %q %q", methodID, fieldID)
			}
			dynamic, static := 0, 0
			for _, edge := range result.Edges {
				if edge.From != methodID || edge.Kind != basetypes.EdgeWrites {
					continue
				}
				if edge.Meta[basetypes.MetaDynKey] == "key" {
					dynamic++
					if edge.Line != 3 || edge.SourceCol != 16 || !basetypes.IsUnresolvedTarget(edge.To) || basetypes.ToNodeFromID(edge.To).Name != "[key]" || edge.Meta[basetypes.MetaDynamicKeyKind] != string(basetypes.DynamicKeyUnknown) {
						t.Errorf("dynamic write = %#v", edge)
					}
				} else if edge.To == fieldID {
					static++
					if edge.Line != 3 || edge.SourceCol != 31 {
						t.Errorf("static write position = %#v", edge)
					}
				} else {
					t.Errorf("unexpected method write: %#v", edge)
				}
			}
			if dynamic != 1 || static != 1 {
				t.Errorf("dynamic/static writes = %d/%d, want 1/1", dynamic, static)
			}
		})
	}
}

// TestJSDynamicCallExpressionEvidenceIsBounded checks graph metadata size.
func TestJSDynamicCallExpressionEvidenceIsBounded(t *testing.T) {
	key := strings.Repeat("x", 600)
	source := []byte("function run(obj) { obj['" + key + "'](); }\n")
	result, err := NewJavaScriptExtractor().Extract("bounded_dynamic.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicExpression] == nil {
			continue
		}
		seen++
		expression, ok := edge.Meta[basetypes.MetaDynamicExpression].(string)
		if !ok || len(expression) != 512 {
			t.Errorf("dynamic expression length = %d, want 512", len(expression))
		}
	}
	if seen != 1 {
		t.Errorf("dynamic calls = %d", seen)
	}
}

// TestJSDynamicCallKeyEvidence distinguishes a variable key from a literal key.
func TestJSDynamicCallKeyEvidence(t *testing.T) {
	source := []byte("function run(obj, key) {\n  obj[key]();\n  obj['go']();\n}\n")
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("dynamic_call.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int]struct {
				key  string
				kind basetypes.DynamicKeyKind
			}{
				2: {"key", basetypes.DynamicKeyUnknown},
				3: {"go", basetypes.DynamicKeyLiteral},
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				expected, ok := want[edge.Line]
				if !ok {
					continue
				}
				seen[edge.Line] = true
				if edge.Meta[basetypes.MetaDynKey] != expected.key || edge.Meta[basetypes.MetaDynamicKeyKind] != string(expected.kind) || !basetypes.IsUnresolvedTarget(edge.To) {
					t.Errorf("line %d call = %#v", edge.Line, edge)
				}
			}
			for line := range want {
				if !seen[line] {
					t.Errorf("missing dynamic call on line %d", line)
				}
			}
		})
	}
}
