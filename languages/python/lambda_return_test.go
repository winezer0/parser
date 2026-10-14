package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonLambdaImplicitReturnFlowsToClosure checks expression-bodied returns.
func TestPythonLambdaImplicitReturnFlowsToClosure(t *testing.T) {
	const source = "def make(value):\n    direct = lambda x: x\n    complex = lambda y: y + 1\n"
	options := []struct {
		name                    string
		value                   pipeline.ExtractOptions
		wantDirect, wantComplex int
	}{
		{"default", pipeline.DefaultExtractOptions(), 1, 0},
		{"full", pipeline.FullValueFlowOptions(), 1, 2},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options = append(options, struct {
		name                    string
		value                   pipeline.ExtractOptions
		wantDirect, wantComplex int
	}{"full_only", fullOnly, 1, 2})
	for _, mode := range options {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("lambda_return.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closureByLine := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure {
					closureByLine[node.StartLine] = node.ID
				}
			}
			if len(closureByLine) != 2 {
				t.Fatalf("closures=%v", closureByLine)
			}
			seen := map[int]map[string]int{2: {}, 3: {}}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || closureByLine[edge.Line] == "" {
					continue
				}
				if edge.To != closureByLine[edge.Line] {
					continue
				}
				name := basetypes.ToNodeFromID(edge.From).Name
				seen[edge.Line][name]++
			}
			if seen[2]["x"] != mode.wantDirect || len(seen[2]) != mode.wantDirect {
				t.Errorf("direct return=%v", seen[2])
			}
			if mode.wantComplex == 0 && len(seen[3]) != 0 || mode.wantComplex == 2 && (seen[3]["y"] != 1 || seen[3]["1"] != 1 || len(seen[3]) != 2) {
				t.Errorf("complex return=%v", seen[3])
			}
		})
	}
}

// TestPythonNestedLambdaReturnUsesClosureValue checks nested callable boundaries.
func TestPythonNestedLambdaReturnUsesClosureValue(t *testing.T) {
	const source = "def make():\n    outer = lambda x: (lambda y: y + x)\n"
	result, err := NewPythonExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("nested_return.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var outer, inner string
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindClosure || node.StartLine != 2 {
			continue
		}
		if outer == "" || node.StartCol < basetypes.ToNodeFromID(outer).StartCol {
			inner = outer
			outer = node.ID
		} else {
			inner = node.ID
		}
	}
	if outer == "" || inner == "" {
		t.Fatalf("closures outer=%q inner=%q", outer, inner)
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.Line == 2 && edge.To == outer {
			seen[edge.From]++
		}
	}
	if len(seen) != 1 || seen[inner] != 1 {
		t.Errorf("outer return sources=%v, want inner closure", seen)
	}
}
