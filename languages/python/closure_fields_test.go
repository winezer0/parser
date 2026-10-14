package python

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonSameLineLambdasOwnTheirFieldReads checks closure identity and owner.
func TestPythonSameLineLambdasOwnTheirFieldReads(t *testing.T) {
	const source = "class Box:\n    def run(self):\n        first = lambda: self.left; second = lambda: self.right\n"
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
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("lambdas.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			type closure struct {
				id  string
				col int
			}
			var closures []closure
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure && node.StartLine == 3 {
					closures = append(closures, closure{id: node.ID, col: node.StartCol})
				}
			}
			if len(closures) != 2 {
				t.Fatalf("closures=%v, want two distinct same-line lambdas", closures)
			}
			sort.Slice(closures, func(i, j int) bool { return closures[i].col < closures[j].col })
			if closures[0].id == closures[1].id || closures[0].col == closures[1].col {
				t.Fatalf("closure identities overlap: %v", closures)
			}
			if closures[0].col != 17 || closures[1].col != 45 {
				t.Errorf("closure columns=%v, want 17 and 45", closures)
			}
			want := map[string]string{"left": closures[0].id, "right": closures[1].id}
			wantCol := map[string]int{"left": 25, "right": 53}
			seen := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || edge.Line != 3 {
					continue
				}
				name := basetypes.ToNodeFromID(edge.To).Name
				if _, ok := want[name]; !ok {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.TypeName != "Box" {
					t.Errorf("%s receiver=%q, want Box", name, target.TypeName)
				}
				if edge.From != want[name] || edge.SourceCol != wantCol[name] {
					t.Errorf("%s read=%#v, want closure %q", name, edge, want[name])
				}
				seen[name]++
			}
			if seen["left"] != 1 || seen["right"] != 1 {
				t.Errorf("field reads=%v, want one per lambda", seen)
			}
		})
	}
}

// TestPythonLambdaParameterShadowsMethodReceiver keeps its field unresolved.
func TestPythonLambdaParameterShadowsMethodReceiver(t *testing.T) {
	const source = "class Box:\n    def run(self):\n        getter = lambda self: self.value\n"
	result, err := NewPythonExtractor().Extract("shadow.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 3 {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing lambda closure")
	}
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 3 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "value" {
			continue
		}
		count++
		if edge.From != closureID || target.TypeName == "Box" || edge.Meta[basetypes.MetaReceiverType] == "Box" {
			t.Errorf("shadowed lambda read=%#v target=%#v", edge, target)
		}
	}
	if count != 1 {
		t.Errorf("value reads=%d, want 1", count)
	}
}

// TestPythonLambdaDefaultReadsInEnclosingMethod checks definition-time access.
func TestPythonLambdaDefaultReadsInEnclosingMethod(t *testing.T) {
	const source = "class Box:\n    def run(self):\n        getter = lambda value=self.default: value\n"
	result, err := NewPythonExtractor().Extract("default.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	methodID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "run" {
			methodID = node.ID
		}
	}
	if methodID == "" {
		t.Fatal("missing run method")
	}
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 3 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "default" {
			continue
		}
		count++
		if edge.From != methodID || target.TypeName != "Box" || edge.SourceCol == 0 {
			t.Errorf("lambda default read=%#v target=%#v", edge, target)
		}
	}
	if count != 1 {
		t.Errorf("default reads=%d, want one enclosing-method read", count)
	}
}

// TestPythonNestedLambdaDefaultReadsInOuterLambda checks deferred definition time.
func TestPythonNestedLambdaDefaultReadsInOuterLambda(t *testing.T) {
	const source = "class Box:\n    def run(self):\n        factory = lambda: (lambda value=self.default: value)\n"
	result, err := NewPythonExtractor().Extract("nested_default.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	type closure struct {
		id  string
		col int
	}
	var closures []closure
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 3 {
			closures = append(closures, closure{id: node.ID, col: node.StartCol})
		}
	}
	if len(closures) != 2 {
		t.Fatalf("nested closures=%v", closures)
	}
	sort.Slice(closures, func(i, j int) bool { return closures[i].col < closures[j].col })
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 3 || basetypes.ToNodeFromID(edge.To).Name != "default" {
			continue
		}
		count++
		if edge.From != closures[0].id || basetypes.ToNodeFromID(edge.To).TypeName != "Box" {
			t.Errorf("nested default read=%#v, want outer lambda %q", edge, closures[0].id)
		}
	}
	if count != 1 {
		t.Errorf("nested default reads=%d, want 1", count)
	}
}
