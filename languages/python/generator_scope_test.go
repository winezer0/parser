package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonGeneratorSeparatesCreationAndIterationCalls checks execution timing.
func TestPythonGeneratorSeparatesCreationAndIterationCalls(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef source():\n    return [1]\ndef make(item):\n    gen = (sink(item) for item in source())\n    sink(gen)\n"
	options := []struct {
		name  string
		value pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options = append(options, struct {
		name  string
		value pipeline.ExtractOptions
	}{"full_only", fullOnly})
	for _, mode := range options {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("generator.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			outerID, generatorID := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "make" {
					outerID = node.ID
				}
				if node.Kind == basetypes.KindClosure && node.StartLine == 6 {
					generatorID = node.ID
				}
			}
			if outerID == "" || generatorID == "" {
				t.Fatalf("callables outer=%q generator=%q", outerID, generatorID)
			}
			calls := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 {
					name := basetypes.ToNodeFromID(edge.To).Name
					calls[name]++
					want := generatorID
					if name == "source" {
						want = outerID
					}
					if edge.From != want {
						t.Errorf("%s call owner=%q, want %q", name, edge.From, want)
					}
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.Line == 6 && basetypes.ToNodeFromID(edge.From).Name == "item" {
					t.Errorf("generator item borrowed outer parameter: %#v", edge)
				}
			}
			if calls["sink"] != 1 || calls["source"] != 1 {
				t.Errorf("calls=%v", calls)
			}
		})
	}
}

// TestPythonGeneratorFieldReadsFollowExecutionPhase checks receiver ownership.
func TestPythonGeneratorFieldReadsFollowExecutionPhase(t *testing.T) {
	const source = "class Box:\n    def make(self):\n        gen = (self.value for item in self.items)\n"
	result, err := NewPythonExtractor().Extract("generator_fields.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	methodID, generatorID := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "make" {
			methodID = node.ID
		}
		if node.Kind == basetypes.KindClosure && node.StartLine == 3 {
			generatorID = node.ID
		}
	}
	if methodID == "" || generatorID == "" {
		t.Fatalf("owners method=%q generator=%q", methodID, generatorID)
	}
	want := map[string]string{"value": generatorID, "items": methodID}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 3 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if want[target.Name] == "" {
			continue
		}
		seen[target.Name]++
		if edge.From != want[target.Name] || target.TypeName != "Box" {
			t.Errorf("%s read=%#v target=%#v", target.Name, edge, target)
		}
	}
	if seen["value"] != 1 || seen["items"] != 1 {
		t.Errorf("reads=%v", seen)
	}
}

// TestPythonGeneratorInsideLambdaPreservesNestedOwners checks both deferred scopes.
func TestPythonGeneratorInsideLambdaPreservesNestedOwners(t *testing.T) {
	const source = "class Box:\n    def make(self):\n        factory = lambda: (self.value for item in self.items)\n"
	result, err := NewPythonExtractor().Extract("nested_generator.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var lambdaID, generatorID string
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindClosure || node.StartLine != 3 {
			continue
		}
		if lambdaID == "" || node.StartCol < basetypes.ToNodeFromID(lambdaID).StartCol {
			generatorID = lambdaID
			lambdaID = node.ID
		} else {
			generatorID = node.ID
		}
	}
	if lambdaID == "" || generatorID == "" {
		t.Fatalf("closures lambda=%q generator=%q", lambdaID, generatorID)
	}
	want := map[string]string{"items": lambdaID, "value": generatorID}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 3 {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if want[name] == "" {
			continue
		}
		seen[name]++
		if edge.From != want[name] {
			t.Errorf("%s owner=%q, want %q", name, edge.From, want[name])
		}
	}
	if seen["items"] != 1 || seen["value"] != 1 {
		t.Errorf("reads=%v, want one per owner", seen)
	}
}

// TestPythonGeneratorLaterClausesUseDeferredOwner checks nested iteration.
func TestPythonGeneratorLaterClausesUseDeferredOwner(t *testing.T) {
	const source = "def source():\n    return [1]\ndef predicate(value):\n    return True\ndef make(items):\n    gen = (value for item in items for value in source() if predicate(value))\n"
	result, err := NewPythonExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("generator_clauses.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 6 {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing generator")
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 6 {
			continue
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		seen[name]++
		if edge.From != closureID {
			t.Errorf("%s owner=%q, want generator", name, edge.From)
		}
	}
	if seen["source"] != 1 || seen["predicate"] != 1 {
		t.Errorf("later calls=%v", seen)
	}
}
