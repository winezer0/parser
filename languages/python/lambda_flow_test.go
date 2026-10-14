package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonSameLineLambdaCallsAndArgumentsOwnTheirFacts checks callable ownership.
func TestPythonSameLineLambdaCallsAndArgumentsOwnTheirFacts(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef outer():\n    left = lambda x: sink(x); right = lambda y: sink(y)\n"
	options := []struct {
		name  string
		value pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options = append(options, struct {
		name  string
		value pipeline.ExtractOptions
	}{"full_only", fullOnly})
	for _, mode := range options {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("lambda_flow.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closureByCol := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure && node.StartLine == 4 {
					closureByCol[node.StartCol] = node.ID
				}
			}
			if len(closureByCol) != 2 {
				t.Fatalf("closures=%v", closureByCol)
			}
			counts := map[basetypes.EdgeKind]map[int]int{
				basetypes.EdgeCalls: {}, basetypes.EdgeArgOf: {},
			}
			for _, edge := range result.Edges {
				if edge.Line != 4 || (edge.Kind != basetypes.EdgeCalls && edge.Kind != basetypes.EdgeArgOf) {
					continue
				}
				if basetypes.ToNodeFromID(edge.To).Name != "sink" {
					continue
				}
				wantCol := 0
				if edge.SourceCol == 22 {
					wantCol = 12
				} else if edge.SourceCol == 49 {
					wantCol = 39
				}
				if wantCol == 0 {
					t.Errorf("unexpected call position: %#v", edge)
					continue
				}
				counts[edge.Kind][wantCol]++
				if edge.Kind == basetypes.EdgeCalls && edge.From != closureByCol[wantCol] {
					t.Errorf("call owner=%q, want closure at %d", edge.From, wantCol)
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.Meta[basetypes.MetaCallerCallable] != closureByCol[wantCol] {
					t.Errorf("argument owner=%v, want closure at %d", edge.Meta[basetypes.MetaCallerCallable], wantCol)
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.Meta[basetypes.MetaArgIndex] != 1 {
					t.Errorf("argument slot=%v, want 1", edge.Meta[basetypes.MetaArgIndex])
				}
			}
			for _, col := range []int{12, 39} {
				if counts[basetypes.EdgeCalls][col] != 1 || counts[basetypes.EdgeArgOf][col] != 1 {
					t.Errorf("closure at %d facts=%v", col, counts)
				}
			}
		})
	}
}

// TestPythonLambdaFullFlowCandidateIsIndependentOfEnclosingFunction checks selection.
func TestPythonLambdaFullFlowCandidateIsIndependentOfEnclosingFunction(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef outer():\n    left = lambda x: sink(x + 1); right = lambda y: sink(y + 2)\n"
	baseline, err := NewPythonExtractor().Extract("lambda_budget.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var leftID, rightID, outerID string
	for _, node := range baseline.Nodes {
		switch {
		case node.Kind == basetypes.KindClosure && node.StartLine == 4 && node.StartCol == 12:
			leftID = node.ID
		case node.Kind == basetypes.KindClosure && node.StartLine == 4 && node.StartCol == 43:
			rightID = node.ID
		case node.Kind == basetypes.KindFunction && node.Name == "outer":
			outerID = node.ID
		}
	}
	if leftID == "" || rightID == "" || outerID == "" {
		t.Fatalf("missing callable IDs: %q %q %q", leftID, rightID, outerID)
	}
	for _, selected := range []struct {
		name, id string
		wantCol  int
	}{
		{"left", leftID, 22}, {"outer", outerID, 0},
	} {
		t.Run(selected.name, func(t *testing.T) {
			options := pipeline.FullValueFlowForCandidates(selected.id)
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewPythonExtractorWithOptions(options).Extract("lambda_budget.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var cols []int
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.Line == 4 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
					cols = append(cols, edge.SourceCol)
					if edge.Meta[basetypes.MetaCallerCallable] != selected.id {
						t.Errorf("unexpected owner: %#v", edge)
					}
				}
			}
			if selected.wantCol == 0 && len(cols) != 0 || selected.wantCol != 0 && (len(cols) != 2 || cols[0] != selected.wantCol || cols[1] != selected.wantCol) {
				t.Errorf("arg_of source columns=%v, want selected lambda at %d", cols, selected.wantCol)
			}
		})
	}
}

// TestPythonLambdaDefaultCallBelongsToDefiningFunction checks definition-time flow.
func TestPythonLambdaDefaultCallBelongsToDefiningFunction(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef outer():\n    fn = lambda x=sink(1): x\n"
	for _, mode := range []struct {
		name  string
		value pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("lambda_default.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			outerID := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "outer" {
					outerID = node.ID
				}
			}
			if outerID == "" {
				t.Fatal("missing outer")
			}
			count := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 4 || basetypes.ToNodeFromID(edge.To).Name != "sink" {
					continue
				}
				count++
				if edge.Meta[basetypes.MetaCallerCallable] != outerID || edge.SourceCol != 19 {
					t.Errorf("default argument=%#v", edge)
				}
			}
			if count != 1 {
				t.Errorf("arg_of count=%d, want 1", count)
			}
		})
	}
}
