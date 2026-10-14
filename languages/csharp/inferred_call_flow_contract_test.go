package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpInferredReceiverFlowTargets keeps structural and value-flow call endpoints aligned.
func TestCSharpInferredReceiverFlowTargets(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full_only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			const source = `class Box { public int Echo<T>(int item) { return item; } }
class Service {
 int Run(int input) {
  var box = new Box();
  int result = box.Echo<int>(input);
  return result;
 }
}`
			result, err := NewCSharpExtractorWithOptions(options).Extract("inferred.cs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var method, input, output string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Echo" {
					method = node.ID
				}
				if node.Kind == basetypes.KindParam && node.Name == "input" {
					input = node.ID
				}
				if node.Kind == basetypes.KindLocal && node.Name == "result" {
					output = node.ID
				}
			}
			if method == "" || input == "" || output == "" {
				t.Fatal("missing declaration identities")
			}
			seen := map[basetypes.EdgeKind]bool{}
			for _, edge := range result.Edges {
				if edge.Line != 5 {
					continue
				}
				switch edge.Kind {
				case basetypes.EdgeCalls:
					if edge.To != method {
						t.Errorf("call target=%s want=%s", edge.To, method)
					}
					seen[edge.Kind] = true
				case basetypes.EdgeArgOf:
					if edge.From != input || edge.To != method {
						t.Errorf("argument edge=%+v", edge)
					}
					seen[edge.Kind] = true
				case basetypes.EdgeReturnsTo:
					if edge.From != method || edge.To != output {
						t.Errorf("result edge=%+v", edge)
					}
					seen[edge.Kind] = true
				}
			}
			for _, kind := range []basetypes.EdgeKind{basetypes.EdgeCalls, basetypes.EdgeArgOf, basetypes.EdgeReturnsTo} {
				if !seen[kind] {
					t.Errorf("missing %s", kind)
				}
			}
		})
	}
}
