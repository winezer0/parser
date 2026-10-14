package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTypeScriptClosureCallOwner checks call ownership across nested callable boundaries.
func TestTypeScriptClosureCallOwner(t *testing.T) {
	src := []byte(`function sink(value: number) {}
function outer() {
  const inner = () => { sink(1); };
  sink(2);
}`)
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("closure-calls.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var closureID, outerID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure && node.StartLine == 3 {
					closureID = node.ID
				}
				if node.Kind == basetypes.KindFunction && node.Name == "outer" {
					outerID = node.ID
				}
			}
			if closureID == "" || outerID == "" {
				t.Fatalf("missing owners: closure=%q outer=%q", closureID, outerID)
			}
			owners := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "sink" && (edge.Line == 3 || edge.Line == 4) {
					owners[edge.Line] = edge.From
				}
			}
			if owners[3] != closureID || owners[4] != outerID {
				t.Fatalf("call owners = %v; want line 3 closure %q, line 4 outer %q", owners, closureID, outerID)
			}
		})
	}
}

// TestTypeScriptSameLineClosureCalls checks byte-range ownership when callable ranges share a line.
func TestTypeScriptSameLineClosureCalls(t *testing.T) {
	line := "function outer(){ const inner=()=>{sink(1)};sink(2) }"
	src := []byte("function sink(value: number) {}\n" + line)
	result, err := NewTypeScriptExtractor().Extract("closure-line.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID, outerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			outerID = node.ID
		}
	}
	owners := map[int]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 2 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			owners[edge.SourceCol] = edge.From
		}
	}
	innerCol := strings.Index(line, "sink(1)") + 1
	outerCol := strings.Index(line, "sink(2)") + 1
	if closureID == "" || outerID == "" || owners[innerCol] != closureID || owners[outerCol] != outerID {
		t.Fatalf("same-line call owners=%v, inner=%q at %d, outer=%q at %d", owners, closureID, innerCol, outerID, outerCol)
	}
}

// TestTypeScriptMultiFunctionSameLineCalls checks ownership after preceding functions.
func TestTypeScriptMultiFunctionSameLineCalls(t *testing.T) {
	src := []byte(`function sink(value: number) {}
export function outer() {
  const inner = () => { sink(1); };
  sink(2);
}
export function compact(){ const inner=()=>{sink(3)};sink(4) }`)
	result, err := NewTypeScriptExtractor().Extract("ClosureCalls.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var compactID, closureID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "compact" {
			compactID = node.ID
		}
		if node.Kind == basetypes.KindClosure && node.StartLine == 6 {
			closureID = node.ID
		}
	}
	owners := map[int]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			owners[edge.SourceCol] = edge.From
		}
	}
	if compactID == "" || closureID == "" || len(owners) != 2 || owners[45] != closureID || owners[54] != compactID {
		t.Fatalf("call owners=%v; compact=%q closure=%q", owners, compactID, closureID)
	}
}
