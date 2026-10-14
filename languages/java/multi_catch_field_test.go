package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaMultiCatchFieldDoesNotChooseOneType rejects ambiguous receivers.
func TestJavaMultiCatchFieldDoesNotChooseOneType(t *testing.T) {
	const source = `class A extends Exception { int x; }
class B extends Exception { int x; }
class Use {
 void sink(int value) {}
 void run() { try { throw new A(); } catch (A | B problem) { sink(problem.x); } }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("multi-catch.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]bool{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fields[node.ID] = true
				}
			}
			if len(fields) != 2 {
				t.Fatalf("missing competing fields: %v", fields)
			}
			for _, edge := range result.Edges {
				if edge.Line != 5 {
					continue
				}
				if edge.Kind == basetypes.EdgeReads && fields[edge.To] {
					t.Errorf("multi-catch chose one field: %#v", edge)
				}
				if edge.Kind == basetypes.EdgeArgOf && fields[edge.From] {
					t.Errorf("multi-catch chose one argument source: %#v", edge)
				}
			}
		})
	}
}
