package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonGeneratorCapturesOnlyDeferredFreeVariables checks lexical capture.
func TestPythonGeneratorCapturesOnlyDeferredFreeVariables(t *testing.T) {
	const source = "def make(items, factor, others):\n    gen = (item * factor for item in items for other in others if other)\n"
	result, err := NewPythonExtractor().Extract("generator_capture.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	generatorID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 2 {
			generatorID = node.ID
		}
	}
	if generatorID == "" {
		t.Fatal("missing generator")
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCaptures || edge.From != generatorID {
			continue
		}
		seen[basetypes.ToNodeFromID(edge.To).Name]++
	}
	if len(seen) != 2 || seen["factor"] != 1 || seen["others"] != 1 {
		t.Errorf("captures=%v, want factor and others", seen)
	}
}

// TestPythonGeneratorCapturedParameterFlowsToCall checks safe captured value flow.
func TestPythonGeneratorCapturedParameterFlowsToCall(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef make(items, factor):\n    gen = (sink(factor + 1) for item in items)\n"
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("generator_factor.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	generatorID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 4 {
			generatorID = node.ID
		}
	}
	if generatorID == "" {
		t.Fatal("missing generator")
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 4 || edge.SourceCol != 12 {
			continue
		}
		if edge.Meta[basetypes.MetaCallerCallable] != generatorID {
			t.Errorf("owner=%v", edge.Meta[basetypes.MetaCallerCallable])
		}
		seen[basetypes.ToNodeFromID(edge.From).Name]++
	}
	if len(seen) != 2 || seen["factor"] != 1 || seen["1"] != 1 {
		t.Errorf("sources=%v, want factor and 1", seen)
	}
}

// TestPythonGeneratorCapturedLocalFlowsToCall checks a direct enclosing local binding.
func TestPythonGeneratorCapturedLocalFlowsToCall(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef make(items):\n    seed = 42\n    gen = (sink(seed + 1) for item in items)\n"
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("generator_local.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var generatorID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 5 {
			generatorID = node.ID
		}
	}
	if generatorID == "" {
		t.Fatal("missing generator")
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 5 || edge.SourceCol != 12 {
			continue
		}
		if edge.Meta[basetypes.MetaCallerCallable] != generatorID {
			t.Errorf("owner=%v", edge.Meta[basetypes.MetaCallerCallable])
		}
		seen[basetypes.ToNodeFromID(edge.From).Name]++
	}
	if len(seen) != 2 || seen["seed"] != 1 || seen["1"] != 1 {
		t.Errorf("sources=%v, want seed and 1", seen)
	}
}

// TestPythonGeneratorDoesNotConfirmConditionalLocal checks ambiguous bindings.
func TestPythonGeneratorDoesNotConfirmConditionalLocal(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef make(items, seed, flag):\n    if flag:\n        seed = 42\n    gen = (sink(seed + 1) for item in items)\n"
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("generator_branch.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 6 || edge.SourceCol != 12 {
			continue
		}
		if basetypes.ToNodeFromID(edge.From).Name == "seed" {
			t.Errorf("ambiguous seed was confirmed: %+v", edge)
		}
	}
}

// TestPythonNestedGeneratorKeepsLocalAtInnerOwner checks nested closure flow.
func TestPythonNestedGeneratorKeepsLocalAtInnerOwner(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef make(items, ys):\n    seed = 42\n    outer = ((sink(seed + 1) for y in ys) for x in items)\n"
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("nested_generators.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	innerID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 5 && node.StartCol == 14 {
			innerID = node.ID
		}
	}
	if innerID == "" {
		t.Fatal("missing inner generator")
	}
	sources := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 5 || edge.SourceCol != 15 {
			continue
		}
		if edge.Meta[basetypes.MetaCallerCallable] != innerID {
			t.Errorf("inner call owner=%v, want %s", edge.Meta[basetypes.MetaCallerCallable], innerID)
		}
		sources[basetypes.ToNodeFromID(edge.From).Name]++
	}
	if len(sources) != 2 || sources["seed"] != 1 || sources["1"] != 1 {
		t.Errorf("sources=%v", sources)
	}
}

// TestPythonLambdaCapturesGeneratorEagerIterableOnly checks nested timing.
func TestPythonLambdaCapturesGeneratorEagerIterableOnly(t *testing.T) {
	const source = "def make(items, factor):\n    factory = lambda: (item * factor for item in items)\n"
	result, err := NewPythonExtractor().Extract("lambda_generator_capture.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var lambdaID, generatorID string
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindClosure || node.StartLine != 2 {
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
		t.Fatalf("closures=%q/%q", lambdaID, generatorID)
	}
	seen := map[string]map[string]int{lambdaID: {}, generatorID: {}}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && seen[edge.From] != nil {
			seen[edge.From][basetypes.ToNodeFromID(edge.To).Name]++
		}
	}
	if len(seen[lambdaID]) != 1 || seen[lambdaID]["items"] != 1 {
		t.Errorf("lambda captures=%v", seen[lambdaID])
	}
	if len(seen[generatorID]) != 1 || seen[generatorID]["factor"] != 1 {
		t.Errorf("generator captures=%v", seen[generatorID])
	}
}
