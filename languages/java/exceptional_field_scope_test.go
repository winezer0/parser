package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaExceptionalScopeRestoresReceiver checks catch and resource bindings.
func TestJavaExceptionalScopeRestoresReceiver(t *testing.T) {
	const source = `class Box { int x; }
class Problem extends Exception { int x; }
class Resource implements AutoCloseable { int x; public void close() {} }
class Use {
 Box p;
 void sink(int value) {}
 void catchCase() {
  try { throw new Problem(); } catch (Problem p) { sink(p.x); }
  sink(p.x);
 }
 void resourceCase() throws Exception {
  try (Resource p = new Resource()) { sink(p.x); }
  sink(p.x);
 }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"structural", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("exceptional-scope.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fields[node.TypeName] = node.ID
				}
			}
			want := map[int]string{8: fields["Problem"], 9: fields["Box"], 12: fields["Resource"], 13: fields["Box"]}
			if len(fields) != 3 {
				t.Fatalf("field declarations = %#v", fields)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || want[edge.Line] == "" || basetypes.ToNodeFromID(edge.To).Name != "x" {
					continue
				}
				seen[edge.Line]++
				if edge.To != want[edge.Line] {
					t.Errorf("line %d field=%q, want %q", edge.Line, edge.To, want[edge.Line])
				}
			}
			for line := range want {
				if seen[line] != 1 {
					t.Errorf("line %d has %d reads, want one", line, seen[line])
				}
			}
		})
	}
}
