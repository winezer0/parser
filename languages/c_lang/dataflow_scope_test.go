package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCValueFlowUsesSourceScopedBindings checks loop and same-line shadows in both modes.
func TestCValueFlowUsesSourceScopedBindings(t *testing.T) {
	tests := []struct {
		name, source string
	}{
		{name: "same_line", source: "void run(int x) { int before = x; { int x = 2; int inside = x; } int after = x; }"},
		{name: "for_initializer", source: `void run(int x) {
    int before = x;
    for (int x = 2; x < 3; ) { int inside = x; break; }
    int after = x;
}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
				result, err := NewCExtractorWithOptions(options).Extract("flow_scope.c", []byte(tt.source), nil)
				if err != nil {
					t.Fatal(err)
				}
				var paramID, shadowID string
				targets := map[string]string{}
				for _, node := range result.Nodes {
					if node.Name == "x" && node.Kind == basetypes.KindParam {
						paramID = node.ID
					}
					if node.Name == "x" && node.Kind == basetypes.KindLocal {
						shadowID = node.ID
					}
					if node.Kind == basetypes.KindLocal {
						targets[node.Name] = node.ID
					}
				}
				if paramID == "" || shadowID == "" || targets["before"] == "" || targets["inside"] == "" || targets["after"] == "" {
					t.Fatalf("missing nodes: param=%q shadow=%q targets=%#v", paramID, shadowID, targets)
				}
				want := map[string]string{targets["before"]: paramID, targets["inside"]: shadowID, targets["after"]: paramID}
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeValueFlow {
						continue
					}
					from, ok := want[edge.To]
					if !ok {
						continue
					}
					if edge.From != from {
						t.Errorf("flow to %q from %q, want %q", edge.To, edge.From, from)
					}
					delete(want, edge.To)
				}
				if len(want) != 0 {
					t.Errorf("missing scoped flows: %#v", want)
				}
			}
		})
	}
}

// TestCValueFlowDoesNotUseFutureLocal prevents an early global read from binding a later local.
func TestCValueFlowDoesNotUseFutureLocal(t *testing.T) {
	source := []byte(`int x = 1;
void run(void) {
    int early = x;
    int x = 2;
    int after = x;
}
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCExtractorWithOptions(options).Extract("future.c", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		locals := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindLocal {
				locals[node.Name] = node.ID
			}
		}
		if locals["x"] == "" || locals["early"] == "" || locals["after"] == "" {
			t.Fatalf("missing locals: %#v", locals)
		}
		foundAfter := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeValueFlow || edge.From != locals["x"] {
				continue
			}
			if edge.To == locals["early"] {
				t.Error("future local flowed into earlier initializer")
			}
			if edge.To == locals["after"] {
				foundAfter = true
			}
		}
		if !foundAfter {
			t.Error("missing flow from local x to after")
		}
	}
}
