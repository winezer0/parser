package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSClosurePatternBindingsKeepOuterCaptureSeparate checks nested parameter bindings.
func TestTSClosurePatternBindingsKeepOuterCaptureSeparate(t *testing.T) {
	tests := []struct {
		name, body string
		capture    bool
	}{
		{"array_rest_shadows", "([secret, ...rest]: string[]) => secret + rest[0]", false},
		{"object_shorthand_shadows", "({secret}: {secret: string}) => secret", false},
		{"object_default_reads_outer", "({item = secret}: {item?: string}) => item", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			src := []byte("function outer(secret: string) { return " + test.body + "; }")
			result, err := NewTypeScriptExtractor().Extract("capture-pattern.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			captured := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCaptures && edge.Meta[basetypes.MetaName] == "secret" {
					captured = true
				}
			}
			if captured != test.capture {
				t.Fatalf("secret captured=%v, want %v", captured, test.capture)
			}
		})
	}
}

// TestTSClosureObjectKeyDoesNotBecomeCapture distinguishes keys from values.
func TestTSClosureObjectKeyDoesNotBecomeCapture(t *testing.T) {
	src := []byte("function outer(secret: string, actual: string) { return () => ({secret: actual, actual}); }")
	result, err := NewTypeScriptExtractor().Extract("capture-object.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	captures := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures {
			if name, ok := edge.Meta[basetypes.MetaName].(string); ok {
				captures[name]++
			}
		}
	}
	if captures["actual"] != 1 || captures["secret"] != 0 {
		t.Fatalf("object literal captures=%v, want only actual", captures)
	}
}

// TestTSNestedDefaultClosureOwnsItsCapture checks callable ownership in parameter defaults.
func TestTSNestedDefaultClosureOwnsItsCapture(t *testing.T) {
	src := []byte(`function outer(secret: string) {
  return (fn = () => secret) => fn();
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-default.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closures := []*basetypes.Node{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindClosure {
			closures = append(closures, node)
		}
	}
	if len(closures) != 2 {
		t.Fatalf("default closures=%d, want 2", len(closures))
	}
	outer, inner := closures[0], closures[1]
	if outer.StartCol > inner.StartCol {
		outer, inner = inner, outer
	}
	captures, member := 0, 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.Meta[basetypes.MetaName] == "secret" {
			if edge.From != inner.ID {
				t.Fatalf("secret captured by %s, want nested closure %s", edge.From, inner.ID)
			}
			captures++
		}
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == inner.ID && edge.To == outer.ID {
			member++
		}
	}
	if captures != 1 || member != 1 {
		t.Fatalf("inner captures=%d member_of=%d", captures, member)
	}
}

// TestTSNestedDefaultClosureOwnsCallFlow checks call facts across value-flow modes.
func TestTSNestedDefaultClosureOwnsCallFlow(t *testing.T) {
	src := []byte(`function sink(value: string) {}
function outer(secret: string) {
  return (fn = () => sink(secret)) => fn();
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("nested-default-flow.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var inner string
			innerCol := 0
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindClosure && node.StartLine == 3 && node.StartCol > innerCol {
					inner = node.ID
					innerCol = node.StartCol
				}
			}
			if inner == "" {
				t.Fatal("missing nested parameter closure")
			}
			calls, arguments := 0, 0
			for _, edge := range result.Edges {
				if edge.Line != 3 || basetypes.ToNodeFromID(edge.To).Name != "sink" {
					continue
				}
				if edge.Kind == basetypes.EdgeCalls {
					if edge.From != inner {
						t.Fatalf("sink call borrowed owner %s", edge.From)
					}
					calls++
				}
				if edge.Kind == basetypes.EdgeArgOf {
					arguments++
				}
			}
			if calls != 1 || arguments != 1 {
				t.Fatalf("sink calls=%d arg_of=%d", calls, arguments)
			}
		})
	}
}
